package dto

import (
	"encoding/json"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestUserSubscriptionFromServiceModelLimits(t *testing.T) {
	daily := 10.0
	sub := &service.UserSubscription{
		ID: 1,
		ModelLimits: []service.SubscriptionModelLimit{{
			Model: "gpt-5", LimitType: service.SubscriptionModelLimitTypeUSD,
			DailyLimit: &daily, DailyUsage: 2.5, WeeklyUsage: 3, MonthlyUsage: 4,
		}},
	}
	out := UserSubscriptionFromService(sub)
	require.Len(t, out.ModelLimits, 1)
	require.Equal(t, "gpt-5", out.ModelLimits[0].Model)
	require.Equal(t, 2.5, out.ModelLimits[0].DailyUsage)
	require.Nil(t, out.ModelLimits[0].WeeklyLimit)

	raw, err := json.Marshal(out)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"model_limits":[{"model":"gpt-5","limit_type":"usd","daily_limit":10,"weekly_limit":null,"monthly_limit":null,"daily_usage":2.5,"weekly_usage":3,"monthly_usage":4}]`)

	// No limits still serializes as an empty array, not null.
	raw, err = json.Marshal(UserSubscriptionFromService(&service.UserSubscription{ID: 2}))
	require.NoError(t, err)
	require.Contains(t, string(raw), `"model_limits":[]`)
}
