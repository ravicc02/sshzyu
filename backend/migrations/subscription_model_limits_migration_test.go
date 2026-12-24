package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSubscriptionModelLimitsMigration(t *testing.T) {
	content, err := FS.ReadFile("274_subscription_model_limits.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS subscription_model_limits")
	require.Contains(t, sql, "subscription_id BIGINT NOT NULL REFERENCES user_subscriptions(id) ON DELETE CASCADE")
	require.Contains(t, sql, "CHECK (limit_type IN ('usd', 'tokens', 'requests'))")
	require.Contains(t, sql, "daily_limit NUMERIC(20, 8) NULL")
	require.Contains(t, sql, "daily_usage NUMERIC(20, 8) NOT NULL DEFAULT 0")
	require.Contains(t, sql, "CREATE UNIQUE INDEX IF NOT EXISTS idx_subscription_model_limits_sub_model ON subscription_model_limits (subscription_id, lower(model))")
}
