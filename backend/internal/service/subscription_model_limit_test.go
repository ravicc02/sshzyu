package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func mlF64(v float64) *float64 { return &v }
func mlI64(v int64) *int64     { return &v }

func TestGroupPrimaryQuotaType(t *testing.T) {
	require.Equal(t, SubscriptionModelLimitTypeUSD, (&Group{}).PrimaryQuotaType())
	require.Equal(t, SubscriptionModelLimitTypeUSD, (&Group{DailyLimitUSD: mlF64(10)}).PrimaryQuotaType())
	require.Equal(t, SubscriptionModelLimitTypeTokens, (&Group{DailyTokenLimit: mlI64(100)}).PrimaryQuotaType())
	require.Equal(t, SubscriptionModelLimitTypeRequests, (&Group{WeeklyRequestLimit: mlI64(5)}).PrimaryQuotaType())
	// Mixed families: USD wins, then tokens over requests (admin UI inference).
	require.Equal(t, SubscriptionModelLimitTypeUSD,
		(&Group{DailyLimitUSD: mlF64(10), DailyTokenLimit: mlI64(100), DailyRequestLimit: mlI64(5)}).PrimaryQuotaType())
	require.Equal(t, SubscriptionModelLimitTypeTokens,
		(&Group{DailyTokenLimit: mlI64(100), DailyRequestLimit: mlI64(5)}).PrimaryQuotaType())
}

func TestNormalizeSubscriptionModelLimits(t *testing.T) {
	limits, err := NormalizeSubscriptionModelLimits([]SubscriptionModelLimitInput{
		{Model: " gpt-5 ", DailyLimit: mlF64(10), WeeklyLimit: mlF64(0)},
		{Model: "claude-opus-4", MonthlyLimit: mlF64(99.5)},
	}, SubscriptionModelLimitTypeUSD)
	require.NoError(t, err)
	require.Len(t, limits, 2)
	require.Equal(t, "gpt-5", limits[0].Model)
	require.Equal(t, SubscriptionModelLimitTypeUSD, limits[0].LimitType)
	require.NotNil(t, limits[0].DailyLimit)
	require.Nil(t, limits[0].WeeklyLimit, "0 means unlimited")

	_, err = NormalizeSubscriptionModelLimits([]SubscriptionModelLimitInput{{Model: " "}}, SubscriptionModelLimitTypeUSD)
	require.ErrorIs(t, err, ErrInvalidSubscriptionModelLimits)

	_, err = NormalizeSubscriptionModelLimits([]SubscriptionModelLimitInput{
		{Model: "gpt-5"}, {Model: "GPT-5"},
	}, SubscriptionModelLimitTypeUSD)
	require.ErrorIs(t, err, ErrInvalidSubscriptionModelLimits)

	_, err = NormalizeSubscriptionModelLimits([]SubscriptionModelLimitInput{
		{Model: "gpt-5", DailyLimit: mlF64(-1)},
	}, SubscriptionModelLimitTypeUSD)
	require.ErrorIs(t, err, ErrInvalidSubscriptionModelLimits)

	_, err = NormalizeSubscriptionModelLimits([]SubscriptionModelLimitInput{
		{Model: "gpt-5", DailyLimit: mlF64(1.5)},
	}, SubscriptionModelLimitTypeTokens)
	require.ErrorIs(t, err, ErrInvalidSubscriptionModelLimits)
}

func TestCheckModelLimitUsage(t *testing.T) {
	require.NoError(t, CheckModelLimitUsage(nil))
	require.NoError(t, CheckModelLimitUsage(&SubscriptionModelLimit{
		Model: "gpt-5", DailyLimit: mlF64(10), DailyUsage: 9.99,
	}))
	err := CheckModelLimitUsage(&SubscriptionModelLimit{
		Model: "gpt-5", LimitType: SubscriptionModelLimitTypeUSD, DailyLimit: mlF64(10), DailyUsage: 10,
	})
	require.ErrorIs(t, err, ErrDailyLimitExceeded)
	err = CheckModelLimitUsage(&SubscriptionModelLimit{
		Model: "gpt-5", WeeklyLimit: mlF64(10), WeeklyUsage: 11,
	})
	require.ErrorIs(t, err, ErrWeeklyLimitExceeded)
	err = CheckModelLimitUsage(&SubscriptionModelLimit{
		Model: "gpt-5", MonthlyLimit: mlF64(10), MonthlyUsage: 10,
	})
	require.ErrorIs(t, err, ErrMonthlyLimitExceeded)
}

type modelLimitSubRepoStub struct {
	userSubRepoNoop
	sub     *UserSubscription
	limits  []SubscriptionModelLimit
	created bool
}

func (s *modelLimitSubRepoStub) ExistsByUserIDAndGroupID(context.Context, int64, int64) (bool, error) {
	return s.sub != nil, nil
}
func (s *modelLimitSubRepoStub) GetByUserIDAndGroupID(context.Context, int64, int64) (*UserSubscription, error) {
	cp := *s.sub
	cp.ModelLimits = s.limits
	return &cp, nil
}
func (s *modelLimitSubRepoStub) Create(_ context.Context, sub *UserSubscription) error {
	sub.ID = 42
	cp := *sub
	s.sub = &cp
	s.created = true
	return nil
}
func (s *modelLimitSubRepoStub) GetByID(context.Context, int64) (*UserSubscription, error) {
	cp := *s.sub
	cp.ModelLimits = s.limits
	return &cp, nil
}
func (s *modelLimitSubRepoStub) ReplaceModelLimits(_ context.Context, _ int64, limits []SubscriptionModelLimit) error {
	s.limits = limits
	return nil
}
func (s *modelLimitSubRepoStub) GetModelLimit(_ context.Context, _ int64, model string) (*SubscriptionModelLimit, error) {
	return FindModelLimit(s.limits, model), nil
}
func (s *modelLimitSubRepoStub) ResetModelLimitUsage(context.Context, int64, bool, bool, bool) error {
	return nil
}

func TestAssignSubscriptionWithModelLimits(t *testing.T) {
	group := &Group{
		ID: 9, SubscriptionType: SubscriptionTypeSubscription,
		DailyTokenLimit: mlI64(1_000_000),
	}
	repo := &modelLimitSubRepoStub{}
	svc := &SubscriptionService{
		groupRepo:   &subscriptionGroupRepoStub{group: group},
		userSubRepo: repo,
		now:         time.Now,
	}
	sub, err := svc.AssignSubscription(context.Background(), &AssignSubscriptionInput{
		UserID: 7, GroupID: 9, ValidityDays: 30,
		ModelLimits: []SubscriptionModelLimitInput{
			{Model: "gpt-5", DailyLimit: mlF64(100000)},
		},
	})
	require.NoError(t, err)
	require.True(t, repo.created)
	require.Len(t, sub.ModelLimits, 1)
	require.Equal(t, SubscriptionModelLimitTypeTokens, sub.ModelLimits[0].LimitType)

	// Re-assign with new limits replaces them on the existing subscription.
	sub, err = svc.AssignSubscription(context.Background(), &AssignSubscriptionInput{
		UserID: 7, GroupID: 9, ValidityDays: 30,
		ModelLimits: []SubscriptionModelLimitInput{
			{Model: "claude-opus-4", DailyLimit: mlF64(50000)},
		},
	})
	require.NoError(t, err)
	require.Len(t, sub.ModelLimits, 1)
	require.Equal(t, "claude-opus-4", sub.ModelLimits[0].Model)

	// Invalid limits are rejected before touching the subscription.
	_, err = svc.AssignSubscription(context.Background(), &AssignSubscriptionInput{
		UserID: 7, GroupID: 9, ValidityDays: 30,
		ModelLimits: []SubscriptionModelLimitInput{{Model: "gpt-5", DailyLimit: mlF64(-1)}},
	})
	require.ErrorIs(t, err, ErrInvalidSubscriptionModelLimits)
}

func TestBulkAssignSubscriptionWithModelLimitsValidation(t *testing.T) {
	group := &Group{ID: 9, SubscriptionType: SubscriptionTypeSubscription, DailyLimitUSD: mlF64(10)}
	svc := &SubscriptionService{
		groupRepo:   &subscriptionGroupRepoStub{group: group},
		userSubRepo: &modelLimitSubRepoStub{},
		now:         time.Now,
	}
	_, err := svc.BulkAssignSubscription(context.Background(), &BulkAssignSubscriptionInput{
		UserIDs: []int64{1, 2}, GroupID: 9,
		ModelLimits: []SubscriptionModelLimitInput{{Model: ""}},
	})
	require.ErrorIs(t, err, ErrInvalidSubscriptionModelLimits)
}

func TestBillingCacheServiceCheckSubscriptionModelLimit(t *testing.T) {
	repo := &modelLimitSubRepoStub{limits: []SubscriptionModelLimit{{
		Model: "gpt-5", LimitType: SubscriptionModelLimitTypeUSD,
		DailyLimit: mlF64(10), DailyUsage: 10,
	}}}
	svc := &BillingCacheService{subRepo: repo}
	sub := &UserSubscription{ID: 42, ModelLimits: repo.limits}

	ctx := WithRequestedModel(context.Background(), "GPT-5")
	require.ErrorIs(t, svc.checkSubscriptionModelLimit(ctx, sub), ErrDailyLimitExceeded)

	// Other models and missing model context are not limited.
	ctx = WithRequestedModel(context.Background(), "claude-opus-4")
	require.NoError(t, svc.checkSubscriptionModelLimit(ctx, sub))
	require.NoError(t, svc.checkSubscriptionModelLimit(context.Background(), sub))
	require.NoError(t, svc.checkSubscriptionModelLimit(ctx, &UserSubscription{ID: 42}))
}
