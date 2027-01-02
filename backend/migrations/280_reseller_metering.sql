-- NULL distinguishes a unit price from a legacy multiplier. Existing rows keep
-- their exact values. The original debit, margin and grant checks still apply.
ALTER TABLE reseller_settlements
 ALTER COLUMN take DROP NOT NULL, ALTER COLUMN retail DROP NOT NULL,
 ADD COLUMN pricing_version text, ADD COLUMN pricing_snapshot jsonb,
 ADD COLUMN unit text NOT NULL DEFAULT 'legacy', ADD COLUMN spec text NOT NULL DEFAULT '',
 ADD COLUMN quantity numeric(24,10), ADD COLUMN billing_model text,
 ADD COLUMN charge_kind text NOT NULL DEFAULT 'rate',
 ADD CONSTRAINT reseller_charge_shape CHECK (
  ((charge_kind='rate' AND take IS NOT NULL AND retail IS NOT NULL AND retail>=take AND take>0)
   OR (charge_kind='amount' AND take IS NULL AND retail IS NULL AND unit<>'legacy')) AND
  ((unit='legacy' AND charge_kind='rate') OR (unit IN ('token','image','request','second','mixed','other')
    AND quantity IS NOT NULL AND quantity>0 AND pricing_version IS NOT NULL AND pricing_snapshot IS NOT NULL
    AND jsonb_typeof(pricing_snapshot)='object' AND billing_model IS NOT NULL)));
ALTER TABLE usage_logs ALTER COLUMN rate_multiplier DROP NOT NULL;
ALTER TABLE usage_logs ADD CONSTRAINT reseller_usage_price_shape CHECK
 (rate_multiplier IS NOT NULL OR (tenant_id IS NOT NULL AND rate_multiplier_without_model IS NULL)) NOT VALID;
CREATE TABLE reseller_task_quotes (
    tenant_id bigint NOT NULL REFERENCES reseller_tenants(id), customer_id bigint NOT NULL REFERENCES users(id),
    api_key_id bigint NOT NULL, group_id bigint NOT NULL REFERENCES groups(id),
    kind text NOT NULL CHECK(kind IN ('image','batch','video')), task_id text NOT NULL,
    account_id bigint, pricing_version text NOT NULL, snapshot jsonb NOT NULL,
    metadata jsonb NOT NULL DEFAULT '{}', state text NOT NULL DEFAULT 'accepted'
      CHECK(state IN ('accepted','settled','released','review')),
    request_id text, review_reason text, created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(kind,task_id,api_key_id), CHECK(length(task_id) BETWEEN 1 AND 512),
    CHECK(jsonb_typeof(snapshot)='object' AND jsonb_typeof(metadata)='object')
);
CREATE INDEX reseller_tasks_pending ON reseller_task_quotes(tenant_id,group_id) WHERE state IN ('accepted','review');
CREATE TABLE reseller_pricing_issues (
    tenant_id bigint NOT NULL REFERENCES reseller_tenants(id), group_id bigint NOT NULL REFERENCES groups(id),
    customer_id bigint NOT NULL DEFAULT 0, model text NOT NULL, spec text NOT NULL, unit text NOT NULL,
    version text NOT NULL, reason text NOT NULL, created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(tenant_id,group_id,customer_id,model,spec,unit,version)
);
-- The batch worker can run outside any HTTP context. Preserve the entire
-- immutable job quote with the job, before the balance hold or upstream call.
ALTER TABLE batch_image_jobs ADD COLUMN reseller_quote jsonb;
