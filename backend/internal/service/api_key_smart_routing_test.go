//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type smartRouteAccountRepo struct {
	AccountRepository
	byGroup map[int64][]Account
}

func (r *smartRouteAccountRepo) ListModelAvailabilityCandidates(_ context.Context, groupID *int64, _ []string, _ bool) ([]Account, error) {
	if groupID == nil {
		return nil, nil
	}
	return append([]Account{}, r.byGroup[*groupID]...), nil
}

type smartRouteGroupRepo struct {
	GroupRepository
	groups map[int64]*Group
}

func (r *smartRouteGroupRepo) GetByID(_ context.Context, id int64) (*Group, error) {
	group, ok := r.groups[id]
	if !ok {
		return nil, ErrGroupNotFound
	}
	return group, nil
}

func (r *smartRouteGroupRepo) GetByIDLite(_ context.Context, id int64) (*Group, error) {
	group, ok := r.groups[id]
	if !ok {
		return nil, ErrGroupNotFound
	}
	return group, nil
}

func smartRouteGroup(id int64, platform string) *Group {
	return &Group{ID: id, Name: platform, Platform: platform, Status: StatusActive, Hydrated: true, RateMultiplier: 1}
}

func smartRouteAccount(id int64, platform string, schedulable bool, models ...string) Account {
	mapping := map[string]any{}
	for _, model := range models {
		mapping[model] = model
	}
	return Account{
		ID: id, Platform: platform, Type: AccountTypeAPIKey,
		Status: StatusActive, Schedulable: schedulable,
		Credentials: map[string]any{"model_mapping": mapping},
	}
}

func smartRouteService(groups map[int64]*Group, accounts map[int64][]Account) *APIKeyService {
	cfg := &config.Config{RunMode: config.RunModeStandard}
	cfg.Gateway.Scheduling.DbFallbackEnabled = true
	groupRepo := &smartRouteGroupRepo{groups: groups}
	svc := &APIKeyService{groupRepo: groupRepo, cfg: cfg}
	svc.SetSmartRouteSnapshot(NewSchedulerSnapshotService(nil, nil, &smartRouteAccountRepo{byGroup: accounts}, groupRepo, cfg))
	return svc
}

func smartRouteKey(candidates ...int64) *APIKey {
	primary := candidates[0]
	return &APIKey{
		ID: 1, UserID: 2, GroupID: &primary,
		SmartRouting: true, RouteGroupIDs: candidates,
		User: &User{ID: 2, Status: StatusActive},
	}
}

func TestResolveSmartRouteFallsOverWhenPrimaryHasNoSchedulableAccount(t *testing.T) {
	groups := map[int64]*Group{10: smartRouteGroup(10, PlatformOpenAI), 11: smartRouteGroup(11, PlatformAnthropic), 12: smartRouteGroup(12, PlatformOpenAI)}
	accounts := map[int64][]Account{
		10: {smartRouteAccount(100, PlatformOpenAI, false, "gpt-x")},      // disabled for scheduling
		11: {smartRouteAccount(101, PlatformAnthropic, true, "claude-x")}, // catalog lacks the model
		12: {smartRouteAccount(102, PlatformOpenAI, true, "gpt-x")},
	}
	svc := smartRouteService(groups, accounts)
	key := smartRouteKey(10, 11, 12)
	key.Group = groups[10]

	routed, decision := svc.ResolveSmartRoute(context.Background(), key, "gpt-x")
	require.NotNil(t, decision)
	require.Equal(t, int64(12), decision.Group.ID)
	require.Equal(t, 2, decision.Index)
	require.Len(t, decision.Skipped, 2)
	require.Equal(t, "no_schedulable_account", decision.Skipped[0].Reason)
	require.Equal(t, "model_not_in_catalog", decision.Skipped[1].Reason)
	require.Equal(t, int64(12), *routed.GroupID)
	require.Equal(t, int64(12), routed.Group.ID)
	// The shared snapshot key must not be mutated.
	require.Equal(t, int64(10), *key.GroupID)
	require.Equal(t, int64(10), key.Group.ID)
}

func TestResolveSmartRouteStaysOnPrimaryWhenUsable(t *testing.T) {
	groups := map[int64]*Group{10: smartRouteGroup(10, PlatformOpenAI), 12: smartRouteGroup(12, PlatformOpenAI)}
	accounts := map[int64][]Account{
		10: {smartRouteAccount(100, PlatformOpenAI, true, "gpt-x")},
		12: {smartRouteAccount(102, PlatformOpenAI, true, "gpt-x")},
	}
	svc := smartRouteService(groups, accounts)
	key := smartRouteKey(10, 12)
	key.Group = groups[10]

	routed, decision := svc.ResolveSmartRoute(context.Background(), key, "gpt-x")
	require.Same(t, key, routed)
	require.Equal(t, 0, decision.Index)
	require.Empty(t, decision.Skipped)
}

func TestResolveSmartRouteProbeModelNeverLandsOnMismatchedGroup(t *testing.T) {
	groups := map[int64]*Group{10: smartRouteGroup(10, PlatformOpenAI), 12: smartRouteGroup(12, PlatformOpenAI)}
	accounts := map[int64][]Account{
		10: {smartRouteAccount(100, PlatformOpenAI, true, "gpt-x")},
		12: {smartRouteAccount(102, PlatformOpenAI, true, "gpt-x")},
	}
	svc := smartRouteService(groups, accounts)
	key := smartRouteKey(10, 12)
	key.Group = groups[10]

	// Unknown probe model: no candidate catalog contains it, primary is kept
	// for the existing error path instead of hitting route 2.
	routed, decision := svc.ResolveSmartRoute(context.Background(), key, "probe-model")
	require.Same(t, key, routed)
	require.Nil(t, decision.Group)
	require.Len(t, decision.Skipped, 2)

	// Empty model: first candidate with any schedulable account serves.
	routed, decision = svc.ResolveSmartRoute(context.Background(), key, "")
	require.Same(t, key, routed)
	require.Equal(t, int64(10), decision.Group.ID)
}

func TestResolveSmartRouteDisabledKeepsSingleGroupBehavior(t *testing.T) {
	groups := map[int64]*Group{10: smartRouteGroup(10, PlatformOpenAI), 12: smartRouteGroup(12, PlatformOpenAI)}
	accounts := map[int64][]Account{12: {smartRouteAccount(102, PlatformOpenAI, true, "gpt-x")}}
	svc := smartRouteService(groups, accounts)
	key := smartRouteKey(10, 12)
	key.SmartRouting = false
	key.Group = groups[10]

	routed, decision := svc.ResolveSmartRoute(context.Background(), key, "gpt-x")
	require.Same(t, key, routed)
	require.Nil(t, decision)
	require.Equal(t, []int64{10}, key.RouteCandidates())
}

func TestNormalizeSmartRouteGroupIDs(t *testing.T) {
	ids, err := normalizeSmartRouteGroupIDs([]int64{3, 1, 3, 2})
	require.NoError(t, err)
	require.Equal(t, []int64{3, 1, 2}, ids)
	_, err = normalizeSmartRouteGroupIDs([]int64{0})
	require.Error(t, err)
	_, err = normalizeSmartRouteGroupIDs(make([]int64, MaxSmartRouteGroups+1))
	require.Error(t, err)
}

func TestValidateSmartRouteGroupsRejectsCrossPlatform(t *testing.T) {
	groups := map[int64]*Group{
		10: smartRouteGroup(10, PlatformOpenAI),
		11: smartRouteGroup(11, PlatformAnthropic),
		12: smartRouteGroup(12, PlatformOpenAI),
	}
	svc := smartRouteService(groups, nil)
	user := &User{ID: 2, Status: StatusActive}

	err := svc.validateSmartRouteGroups(context.Background(), user, []int64{10, 11})
	require.Error(t, err)
	require.Contains(t, err.Error(), "same platform")

	require.NoError(t, svc.validateSmartRouteGroups(context.Background(), user, []int64{10, 12}))
}
