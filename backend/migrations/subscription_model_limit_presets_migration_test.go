package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSubscriptionModelLimitPresetsMigration(t *testing.T) {
	content, err := FS.ReadFile("275_subscription_model_limit_presets.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS subscription_model_limit_presets")
	require.Contains(t, sql, "name TEXT NOT NULL")
	require.Contains(t, sql, "group_id BIGINT NOT NULL REFERENCES groups(id) ON DELETE CASCADE")
	require.Contains(t, sql, "model_limits JSONB NOT NULL DEFAULT '[]'")
	require.Contains(t, sql, "created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()")
	require.Contains(t, sql, "updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()")
	require.Contains(t, sql, "CREATE UNIQUE INDEX IF NOT EXISTS idx_subscription_model_limit_presets_group_name ON subscription_model_limit_presets (group_id, lower(name))")
}
