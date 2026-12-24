-- Per-subscription per-model usage limits.
-- limit_type snapshots the subscription group's primary quota type at assign
-- time: 'usd' (daily_limit_usd family), 'tokens' (daily_token_limit family)
-- or 'requests' (daily_request_limit family). daily/weekly/monthly limit and
-- usage columns are all expressed in that unit; a NULL limit is unlimited.
CREATE TABLE IF NOT EXISTS subscription_model_limits (
    id              BIGSERIAL PRIMARY KEY,
    subscription_id BIGINT NOT NULL REFERENCES user_subscriptions(id) ON DELETE CASCADE,
    model           TEXT NOT NULL,
    limit_type      TEXT NOT NULL CHECK (limit_type IN ('usd', 'tokens', 'requests')),
    daily_limit     NUMERIC(20, 8) NULL CHECK (daily_limit IS NULL OR daily_limit > 0),
    weekly_limit    NUMERIC(20, 8) NULL CHECK (weekly_limit IS NULL OR weekly_limit > 0),
    monthly_limit   NUMERIC(20, 8) NULL CHECK (monthly_limit IS NULL OR monthly_limit > 0),
    daily_usage     NUMERIC(20, 8) NOT NULL DEFAULT 0,
    weekly_usage    NUMERIC(20, 8) NOT NULL DEFAULT 0,
    monthly_usage   NUMERIC(20, 8) NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Model matching is case-insensitive (client-requested model name), so the
-- uniqueness key folds case as well.
CREATE UNIQUE INDEX IF NOT EXISTS idx_subscription_model_limits_sub_model
    ON subscription_model_limits (subscription_id, lower(model));
