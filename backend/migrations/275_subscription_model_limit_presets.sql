-- Named model-limit presets for subscription assignment.
-- A preset belongs to one subscription group and stores the model_limits
-- template (JSON array of {model, daily_limit, weekly_limit, monthly_limit},
-- null = unlimited) in the group's primary quota unit. Assigning with a
-- preset snapshots its limits into subscription_model_limits; later preset
-- edits or deletion never touch already-assigned subscriptions.
CREATE TABLE IF NOT EXISTS subscription_model_limit_presets (
    id           BIGSERIAL PRIMARY KEY,
    name         TEXT NOT NULL,
    group_id     BIGINT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    model_limits JSONB NOT NULL DEFAULT '[]',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Preset names are unique per group, case-insensitively.
CREATE UNIQUE INDEX IF NOT EXISTS idx_subscription_model_limit_presets_group_name
    ON subscription_model_limit_presets (group_id, lower(name));
