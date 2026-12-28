-- Keep main-site identities NULL. Existing balances and API keys are not rewritten.
CREATE TABLE IF NOT EXISTS reseller_tenants (
    id BIGSERIAL PRIMARY KEY,
    owner_id BIGINT NOT NULL UNIQUE REFERENCES users(id),
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','paused','sealed')),
    brand JSONB NOT NULL DEFAULT '{}'::jsonb,
    distribution NUMERIC(20,8) NOT NULL DEFAULT 0 CHECK (distribution >= 0),
    opening_fee NUMERIC(20,8) NOT NULL DEFAULT 50 CHECK (opening_fee = 50),
    opened_by BIGINT NOT NULL REFERENCES users(id),
    opened_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
ALTER TABLE users ADD COLUMN IF NOT EXISTS tenant_id BIGINT REFERENCES reseller_tenants(id);
CREATE UNIQUE INDEX IF NOT EXISTS users_main_email_active ON users(email) WHERE tenant_id IS NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS users_tenant_email_active ON users(tenant_id, lower(trim(email))) WHERE tenant_id IS NOT NULL AND deleted_at IS NULL;
DROP INDEX IF EXISTS users_email_unique_active;
CREATE INDEX IF NOT EXISTS users_reseller_customers ON users(tenant_id,id) WHERE tenant_id IS NOT NULL AND deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS reseller_domains (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES reseller_tenants(id),
    host TEXT NOT NULL UNIQUE CHECK (host=lower(host) AND length(host) BETWEEN 3 AND 253),
    challenge TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    verified_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS reseller_domains_tenant ON reseller_domains(tenant_id);
CREATE TABLE IF NOT EXISTS reseller_prices (
    tenant_id BIGINT NOT NULL REFERENCES reseller_tenants(id),
    group_id BIGINT NOT NULL REFERENCES groups(id),
    retail NUMERIC(10,4) NOT NULL CHECK (retail>0 AND retail<1000000),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY(tenant_id,group_id)
);
CREATE TABLE IF NOT EXISTS reseller_rate_changes (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES reseller_tenants(id),
    group_id BIGINT NOT NULL REFERENCES groups(id),
    actor_id BIGINT NOT NULL REFERENCES users(id),
    old_rate NUMERIC(10,4) NOT NULL,
    new_rate NUMERIC(10,4) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE OR REPLACE VIEW reseller_current_rates AS
SELECT t.id AS tenant_id, t.owner_id, g.id AS group_id, g.name, g.platform,
       coalesce(r.rate_multiplier,g.rate_multiplier) AS take,
       coalesce(p.retail,r.rate_multiplier,g.rate_multiplier) AS retail,
       (p.retail IS NOT NULL) AS priced
FROM reseller_tenants t JOIN users u ON u.id=t.owner_id AND u.tenant_id IS NULL AND u.deleted_at IS NULL
JOIN groups g ON g.status='active' AND g.deleted_at IS NULL AND g.subscription_type='standard'
LEFT JOIN user_group_rate_multipliers r ON r.group_id=g.id AND r.user_id=u.id
LEFT JOIN reseller_prices p ON p.tenant_id=t.id AND p.group_id=g.id
WHERE u.status='active' AND ((NOT g.is_exclusive AND NOT u.restrict_public_groups) OR EXISTS
    (SELECT 1 FROM user_allowed_groups ag WHERE ag.user_id=u.id AND ag.group_id=g.id));

ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS tenant_id BIGINT REFERENCES reseller_tenants(id);
ALTER TABLE usage_logs ADD COLUMN IF NOT EXISTS tenant_id BIGINT REFERENCES reseller_tenants(id);
CREATE INDEX IF NOT EXISTS api_keys_reseller_user ON api_keys(tenant_id,user_id) WHERE tenant_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS usage_logs_reseller_user ON usage_logs(tenant_id,user_id,created_at DESC) WHERE tenant_id IS NOT NULL;
CREATE OR REPLACE FUNCTION reseller_guard_user() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP='UPDATE' AND NEW.tenant_id IS DISTINCT FROM OLD.tenant_id THEN
        RAISE EXCEPTION 'tenant membership is immutable';
    END IF;
    IF NEW.tenant_id IS NOT NULL AND (NEW.role <> 'user' OR NEW.balance < 0) THEN
        RAISE EXCEPTION 'invalid tenant identity or balance';
    END IF;
    RETURN NEW;
END $$;
CREATE OR REPLACE TRIGGER reseller_guard_user_tenant BEFORE INSERT OR UPDATE OF tenant_id,role,balance ON users
FOR EACH ROW EXECUTE FUNCTION reseller_guard_user();
CREATE OR REPLACE FUNCTION reseller_attach_tenant() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE owner_tenant BIGINT;
BEGIN
    SELECT tenant_id INTO STRICT owner_tenant FROM users WHERE id=NEW.user_id;
    IF NEW.tenant_id IS NOT NULL AND NEW.tenant_id IS DISTINCT FROM owner_tenant THEN
        RAISE EXCEPTION 'tenant mismatch';
    END IF;
    IF TG_OP='UPDATE' AND (NEW.user_id IS DISTINCT FROM OLD.user_id OR owner_tenant IS DISTINCT FROM OLD.tenant_id) THEN
        RAISE EXCEPTION 'cannot transfer a tenant resource';
    END IF;
    NEW.tenant_id := owner_tenant;
    IF TG_TABLE_NAME='usage_logs' AND owner_tenant IS NOT NULL THEN
        IF NOT EXISTS(SELECT 1 FROM api_keys k WHERE k.id=NEW.api_key_id AND k.user_id=NEW.user_id AND k.tenant_id=owner_tenant) THEN
            RAISE EXCEPTION 'usage tenant mismatch';
        END IF;
    END IF;
    RETURN NEW;
END $$;
CREATE OR REPLACE TRIGGER reseller_attach_key BEFORE INSERT OR UPDATE OF tenant_id,user_id ON api_keys
FOR EACH ROW EXECUTE FUNCTION reseller_attach_tenant();
CREATE OR REPLACE TRIGGER reseller_attach_usage BEFORE INSERT OR UPDATE OF tenant_id,user_id,api_key_id ON usage_logs
FOR EACH ROW EXECUTE FUNCTION reseller_attach_tenant();

ALTER TABLE redeem_codes ADD COLUMN IF NOT EXISTS tenant_id BIGINT REFERENCES reseller_tenants(id);
ALTER TABLE redeem_codes ADD COLUMN IF NOT EXISTS reseller_batch TEXT;
ALTER TABLE redeem_codes ADD COLUMN IF NOT EXISTS sold_at TIMESTAMPTZ;
CREATE INDEX IF NOT EXISTS reseller_inventory ON redeem_codes(tenant_id,value,status,sold_at) WHERE tenant_id IS NOT NULL;
CREATE OR REPLACE FUNCTION reseller_guard_code() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP='UPDATE' AND NEW.tenant_id IS DISTINCT FROM OLD.tenant_id THEN
        RAISE EXCEPTION 'code tenant is immutable';
    END IF;
    IF NEW.tenant_id IS NOT NULL AND (NEW.type <> 'balance' OR NEW.expires_at IS NOT NULL OR NEW.max_uses <> 1 OR NEW.value NOT IN (1,5,10,50,100)) THEN
        RAISE EXCEPTION 'invalid reseller code';
    END IF;
    IF NEW.used_by IS NOT NULL AND (SELECT tenant_id FROM users WHERE id=NEW.used_by) IS DISTINCT FROM NEW.tenant_id THEN
        RAISE EXCEPTION 'code tenant mismatch';
    END IF;
    RETURN NEW;
END $$;
CREATE OR REPLACE TRIGGER reseller_guard_code_owner BEFORE INSERT OR UPDATE ON redeem_codes
FOR EACH ROW EXECUTE FUNCTION reseller_guard_code();

CREATE TABLE IF NOT EXISTS reseller_settlements (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES reseller_tenants(id),
    customer_id BIGINT NOT NULL REFERENCES users(id),
    api_key_id BIGINT NOT NULL,
    request_id TEXT NOT NULL,
    group_id BIGINT NOT NULL,
    model TEXT NOT NULL,
    official NUMERIC(20,10) NOT NULL CHECK (official>=0),
    take NUMERIC(10,4) NOT NULL CHECK (take>0),
    retail NUMERIC(10,4) NOT NULL CHECK (retail>=take),
    debit NUMERIC(20,8) NOT NULL CHECK (debit>=0),
    cost NUMERIC(20,8) NOT NULL CHECK (cost>=0),
    margin NUMERIC(20,8) NOT NULL CHECK (margin>=0 AND margin=debit-cost),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(request_id,api_key_id)
);
CREATE INDEX IF NOT EXISTS reseller_settlements_time ON reseller_settlements(tenant_id,created_at DESC);
CREATE TABLE IF NOT EXISTS reseller_funds (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES reseller_tenants(id),
    action TEXT NOT NULL CHECK (action IN ('open','transfer','withdraw')),
    amount NUMERIC(20,8) NOT NULL CHECK (amount>0),
    method TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL CHECK (status IN ('pending','paid','rejected','completed')),
    actor_id BIGINT NOT NULL REFERENCES users(id),
    handled_by BIGINT REFERENCES users(id),
    handled_at TIMESTAMPTZ,
    remark TEXT NOT NULL DEFAULT '',
    operation_id TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(tenant_id,operation_id)
);
CREATE UNIQUE INDEX IF NOT EXISTS reseller_one_opening ON reseller_funds(tenant_id) WHERE action='open';
CREATE INDEX IF NOT EXISTS reseller_funds_queue ON reseller_funds(status,created_at DESC) WHERE action='withdraw';
