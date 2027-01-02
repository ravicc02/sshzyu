package service

import (
	"context"
	"log/slog"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/reseller"
)

// MaxSmartRouteGroups bounds the ordered candidate list on one key.
const MaxSmartRouteGroups = 10

// normalizeSmartRouteGroupIDs validates the candidate list shape (not group
// existence or bind permission; those need the user and are checked by the
// caller). Duplicates collapse to their first occurrence so the stored order
// is exactly the order requests try.
func normalizeSmartRouteGroupIDs(ids []int64) ([]int64, error) {
	if len(ids) > MaxSmartRouteGroups {
		return nil, infraerrors.BadRequest("API_KEY_ROUTE_GROUPS_INVALID", "select at most 10 route groups")
	}
	out := make([]int64, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, infraerrors.BadRequest("API_KEY_ROUTE_GROUPS_INVALID", "route group ids must be positive")
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out, nil
}

// validateSmartRouteGroups checks every candidate exists, is active, is not a
// composite group (composite groups already route internally; nesting them in
// a candidate list would make the effective platform ambiguous), can be
// bound by the user under the same rules as the single-group binding, and
// shares the primary candidate's platform: one key routes within a single
// channel, never across platforms (e.g. OpenAI primary to Claude fallback).
func (s *APIKeyService) validateSmartRouteGroups(ctx context.Context, user *User, ids []int64) error {
	platform := ""
	for _, id := range ids {
		group, err := s.groupRepo.GetByID(ctx, id)
		if err != nil {
			return ErrGroupNotAllowed
		}
		if group.Status != StatusActive || group.Platform == PlatformComposite {
			return ErrGroupNotAllowed
		}
		if platform == "" {
			platform = group.Platform
		} else if group.Platform != platform {
			return infraerrors.BadRequest("API_KEY_ROUTE_GROUPS_PLATFORM_MISMATCH", "route groups must all be on the same platform as the primary route group")
		}
		if !s.canUserBindGroup(ctx, user, group) {
			return ErrGroupNotAllowed
		}
	}
	return nil
}

// SetSmartRouteSnapshot wires the scheduler snapshot used to probe candidate
// groups for schedulable accounts. Without it smart routing stays on the
// primary group (legacy behavior), which keeps unit-constructed services safe.
func (s *APIKeyService) SetSmartRouteSnapshot(snapshot *SchedulerSnapshotService) {
	s.smartRouteSnapshot = snapshot
}

// SmartRouteSkip records why one candidate was passed over.
type SmartRouteSkip struct {
	GroupID int64
	Reason  string
}

// SmartRouteDecision is the outcome of resolving a smart-routing key for one
// request: the group that will serve it and why earlier candidates were not.
type SmartRouteDecision struct {
	Group   *Group
	Index   int // 0-based position in the candidate list
	Skipped []SmartRouteSkip
}

// ResolveSmartRoute picks the effective group for one request on a
// smart-routing key and returns a copy of the key bound to that group
// (GroupID/Group, plus the reseller quote for tenant keys). The input key is
// never mutated: it may be a shared auth-cache snapshot.
//
// Candidates are tried in configured order. A candidate is skipped when the
// group is gone/disabled/no longer bindable, when its model allowlist rejects
// the model, or when it has no schedulable account whose model catalog
// contains the requested model. Only "no schedulable account for this model"
// moves to the next candidate; a group with a usable account always serves,
// even if that account is busy (selection wait plans handle that downstream).
//
// An empty model (client probe / model-less request) never lands on a group
// chosen by model mismatch: the first candidate with any schedulable account
// serves. When no candidate is viable the primary group is kept so the
// existing no-available-account error path reports against it.
func (s *APIKeyService) ResolveSmartRoute(ctx context.Context, apiKey *APIKey, model string) (*APIKey, *SmartRouteDecision) {
	if s == nil || !apiKey.SmartRoutingEnabled() || s.smartRouteSnapshot == nil {
		if reseller.ID(ctx) != 0 && apiKey.SmartRoutingEnabled() {
			return nil, nil
		}
		return apiKey, nil
	}
	model = strings.TrimSpace(model)
	candidates := apiKey.RouteCandidates()
	decision := &SmartRouteDecision{}
	for i, groupID := range candidates {
		group, reason := s.smartRouteCandidateGroup(ctx, apiKey, groupID)
		if reason != "" {
			decision.Skipped = append(decision.Skipped, SmartRouteSkip{GroupID: groupID, Reason: reason})
			continue
		}
		if model != "" && !group.ModelAllowlist.Allows(model) {
			decision.Skipped = append(decision.Skipped, SmartRouteSkip{GroupID: groupID, Reason: "model_not_in_group_allowlist"})
			continue
		}
		if reason := s.smartRouteGroupUsable(ctx, group, model); reason != "" {
			decision.Skipped = append(decision.Skipped, SmartRouteSkip{GroupID: groupID, Reason: reason})
			continue
		}
		if reseller.ID(ctx) > 0 {
			routed, err := s.bindAPIKeyToRouteGroup(ctx, apiKey, group)
			if err != nil {
				decision.Skipped = append(decision.Skipped, SmartRouteSkip{GroupID: groupID, Reason: "no_quote"})
				continue
			}
			if model != "" {
				if !routed.AllowsModel(model) {
					continue
				}
				q, err := reseller.From(ctx).Store.Freeze(ctx, *routed.ResellerQuote, model, reseller.RequestSpec(ctx))
				if err != nil {
					decision.Skipped = append(decision.Skipped, SmartRouteSkip{GroupID: groupID, Reason: "no_offer"})
					continue
				}
				routed.ResellerQuote = q
			}
			decision.Group = group
			decision.Index = i
			return routed, decision
		}
		decision.Group = group
		decision.Index = i
		break
	}
	if decision.Group == nil {
		if reseller.ID(ctx) > 0 {
			return nil, decision
		}
		slog.Info("smart_route_no_viable_candidate",
			"api_key_id", apiKey.ID, "model", model, "candidates", candidates, "skipped", decision.Skipped)
		return apiKey, decision
	}
	if apiKey.GroupID != nil && *apiKey.GroupID == decision.Group.ID && apiKey.Group != nil {
		return apiKey, decision
	}
	routed, err := s.bindAPIKeyToRouteGroup(ctx, apiKey, decision.Group)
	if err != nil {
		// Quote/binding failure for the hit group must not silently bill the
		// primary group; keep the primary and let downstream checks report.
		slog.Warn("smart_route_bind_failed", "api_key_id", apiKey.ID, "group_id", decision.Group.ID, "error", err)
		return apiKey, decision
	}
	slog.Info("smart_route_selected",
		"api_key_id", apiKey.ID, "model", model,
		"from_group_id", derefGroupID(apiKey.GroupID), "to_group_id", decision.Group.ID,
		"route_index", decision.Index, "skipped", decision.Skipped)
	return routed, decision
}

func (s *APIKeyService) smartRouteCandidateGroup(ctx context.Context, apiKey *APIKey, groupID int64) (*Group, string) {
	var group *Group
	if apiKey.Group != nil && apiKey.Group.ID == groupID {
		group = apiKey.Group
	} else {
		loaded, err := s.groupRepo.GetByIDLite(ctx, groupID)
		if err != nil || loaded == nil {
			return nil, "group_not_found"
		}
		group = loaded
	}
	if group.Status != StatusActive {
		return nil, "group_disabled"
	}
	if reseller.ID(ctx) > 0 && apiKey.Group != nil && apiKey.Group.Platform != group.Platform {
		return nil, "platform_mismatch"
	}
	if group.Platform == PlatformComposite {
		return nil, "composite_group"
	}
	if apiKey.User != nil && !s.canUserBindGroup(ctx, apiKey.User, group) {
		return nil, "group_not_bindable"
	}
	return group, ""
}

// smartRouteGroupUsable reports "" when the group has at least one schedulable
// account that can serve the model, else the skip reason. The scheduler
// snapshot already excludes disabled/rate-limited/overloaded accounts, and
// IsModelSupported is the same catalog check account selection applies, so a
// group whose accounts do not carry the model is skipped instead of failing
// selection downstream.
func (s *APIKeyService) smartRouteGroupUsable(ctx context.Context, group *Group, model string) string {
	groupID := group.ID
	accounts, _, err := s.smartRouteSnapshot.ListSchedulableAccounts(ctx, &groupID, group.Platform, false)
	if err != nil {
		return "probe_failed"
	}
	if len(accounts) == 0 {
		return "no_schedulable_account"
	}
	if model == "" {
		return ""
	}
	for i := range accounts {
		if accounts[i].IsModelSupported(model) {
			return ""
		}
	}
	return "model_not_in_catalog"
}

func (s *APIKeyService) bindAPIKeyToRouteGroup(ctx context.Context, apiKey *APIKey, group *Group) (*APIKey, error) {
	routed := *apiKey
	groupID := group.ID
	routed.GroupID = &groupID
	hitGroup := *group
	routed.Group = &hitGroup
	if apiKey.User != nil {
		user := *apiKey.User
		routed.User = &user
	}
	// Tenant keys carry a per-group retail quote; recompute it for the hit
	// group so billing follows the group that actually serves the request.
	if scope := reseller.From(ctx); scope.Site.ID != 0 {
		if scope.Store == nil {
			return nil, ErrAPIKeyNotFound
		}
		quote, err := scope.Store.Quote(ctx, scope.Site.ID, apiKey.UserID, apiKey.ID, group.ID)
		if err != nil {
			return nil, err
		}
		setResellerDisplayRate(&hitGroup, quote)
		if routed.User != nil {
			routed.User.AllowedGroups = []int64{group.ID}
		}
		routed.ResellerQuote = quote
	}
	return &routed, nil
}
