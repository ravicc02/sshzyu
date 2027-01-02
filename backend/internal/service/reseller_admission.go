package service

import (
	"context"
	"github.com/Wei-Shaw/sub2api/internal/reseller"
	"strings"
)

func setResellerDisplayRate(g *Group, q *reseller.Quote) {
	g.RateMultiplier = q.Retail.InexactFloat64()
	// A reseller never falls back to another main-site group on a routing error.
	g.FallbackGroupID = nil
	g.FallbackGroupIDOnInvalidRequest = nil
	g.PeakRateEnabled = false
	g.PeakRateMultiplier = 0
	g.ImageRateIndependent = false
	g.VideoRateIndependent = false
}
func (s *APIKeyService) tenantKey(ctx context.Context, k *APIKey) (*APIKey, error) {
	scope := reseller.From(ctx)
	lookup := reseller.TaskLookup(ctx)
	if scope.Store == nil || k.User == nil || k.User.TenantID != scope.Site.ID && !reseller.IsOwner(ctx, k.User.ID) || !k.User.IsActive() || scope.Site.Status == "sealed" {
		return nil, reseller.ErrDenied
	}
	if lookup.Kind != "" {
		if k.IsExpired() || k.Status != StatusAPIKeyActive && k.Status != StatusAPIKeyQuotaExhausted {
			return nil, reseller.ErrDenied
		}
		if lookup.Kind == "video" {
			task, err := scope.Store.LoadTask(ctx, lookup.Kind, lookup.ID, k.UserID, k.ID)
			if err != nil {
				return nil, err
			}
			g, err := s.groupRepo.GetByIDLite(ctx, task.Quote.GroupID)
			if err != nil || g == nil {
				return nil, reseller.ErrDenied
			}
			group := *g
			setResellerDisplayRate(&group, &task.Quote)
			k.Group = &group
			k.GroupID = &group.ID
			k.ResellerTask = &task
			k.ResellerQuote = &task.Quote
		}
		// The image and batch handlers independently load by (user, key, task).
		if k.GroupID != nil {
			k.User.AllowedGroups = []int64{*k.GroupID}
		}
		return k, nil
	}
	if k.GroupID == nil || k.Group == nil && !k.SmartRoutingEnabled() {
		return nil, reseller.ErrDenied
	}
	var last error = reseller.ErrDenied
	for _, gid := range k.RouteCandidates() {
		group := k.Group
		if group == nil || group.ID != gid {
			var err error
			group, err = s.groupRepo.GetByIDLite(ctx, gid)
			if err != nil || group == nil {
				continue
			}
		}
		if !group.IsActive() || group.IsSubscriptionType() || k.SmartRoutingEnabled() && (group.Platform == PlatformComposite || k.Group != nil && k.Group.Platform != group.Platform) {
			continue
		}
		selected, err := s.bindAPIKeyToRouteGroup(ctx, k, group)
		if err == nil {
			return selected, nil
		}
		last = err
	}
	return nil, last
}

// Called after platform and candidate selection. A price loss rejects only the
// affected model/tier and never falls through to a different group's rate.
func FreezeTenantRequest(ctx context.Context, k *APIKey, model, spec string) error {
	scope := reseller.From(ctx)
	if scope.Site.ID == 0 || reseller.TaskLookup(ctx).Kind != "" {
		return nil
	}
	if k == nil || k.GroupID == nil || k.User == nil || k.ResellerQuote == nil || scope.Store == nil {
		return reseller.ErrDenied
	}
	if err := k.ResellerQuote.ValidateBinding(scope.Site.ID, k.User.ID, k.ID, *k.GroupID); err != nil {
		return err
	}
	if model != "" && !k.AllowsModel(model) {
		return reseller.ErrDenied
	}
	if len(k.ResellerQuote.Cards) > 0 && strings.EqualFold(k.ResellerQuote.Model, model) {
		return nil
	}
	q, err := scope.Store.Freeze(ctx, *k.ResellerQuote, model, spec)
	if err != nil {
		return err
	}
	k.ResellerQuote = q
	return nil
}
