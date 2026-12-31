-- Reseller customer management: balance transfers between the owner's main
-- wallet and a tenant customer, plus an audit trail for customer actions.
--
-- reseller_grant_outstanding tracks the part of a customer's balance that was
-- funded by a transfer out of the owner's main wallet and has not been spent
-- yet. Settlement consumes it instead of debiting the owner's main wallet a
-- second time, and a clawback back to the main wallet is capped at it, so
-- redeem-code balance can never be converted into main-wallet balance.
ALTER TABLE users ADD COLUMN IF NOT EXISTS reseller_grant_outstanding NUMERIC(20,8) NOT NULL DEFAULT 0;
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'users_reseller_grant_outstanding_check') THEN
        ALTER TABLE users ADD CONSTRAINT users_reseller_grant_outstanding_check
            CHECK (reseller_grant_outstanding >= 0 AND (tenant_id IS NOT NULL OR reseller_grant_outstanding = 0));
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS reseller_customer_transfers (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES reseller_tenants(id),
    customer_id BIGINT NOT NULL REFERENCES users(id),
    actor_id BIGINT NOT NULL REFERENCES users(id),
    direction TEXT NOT NULL CHECK (direction IN ('grant','clawback')),
    amount NUMERIC(20,8) NOT NULL CHECK (amount > 0),
    remark TEXT NOT NULL DEFAULT '',
    operation_id TEXT NOT NULL,
    owner_balance_after NUMERIC(20,8) NOT NULL,
    customer_balance_after NUMERIC(20,8) NOT NULL,
    grant_outstanding_after NUMERIC(20,8) NOT NULL CHECK (grant_outstanding_after >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, operation_id)
);
CREATE INDEX IF NOT EXISTS reseller_customer_transfers_customer
    ON reseller_customer_transfers (tenant_id, customer_id, id DESC);

-- One row per management action on a tenant customer (status, password reset,
-- limits, notes, group rates, key toggle, balance transfer). Details never
-- contain passwords or API key material.
CREATE TABLE IF NOT EXISTS reseller_customer_events (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES reseller_tenants(id),
    customer_id BIGINT NOT NULL REFERENCES users(id),
    actor_id BIGINT NOT NULL REFERENCES users(id),
    action TEXT NOT NULL,
    details JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS reseller_customer_events_customer
    ON reseller_customer_events (tenant_id, customer_id, id DESC);

-- Portion of a settlement debit that was already funded by a balance grant,
-- so the owner's main wallet was debited debit - grant_consumed.
ALTER TABLE reseller_settlements ADD COLUMN IF NOT EXISTS grant_consumed NUMERIC(20,8) NOT NULL DEFAULT 0
    CHECK (grant_consumed >= 0 AND grant_consumed <= debit);
