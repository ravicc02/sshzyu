-- Additive. reseller_current_rates stays available as the pre-cutover oracle.
-- None of these relations owns channels, accounts, routes or main-site grants.
ALTER TABLE reseller_tenants ADD COLUMN allocation_mode text NOT NULL DEFAULT 'inherit'
    CHECK (allocation_mode IN ('inherit','selected'));
CREATE TABLE reseller_catalog_groups (
    group_id bigint PRIMARY KEY REFERENCES groups(id),
    scope text NOT NULL CHECK(scope IN ('all','selected','off')),
    providers text[] NOT NULL DEFAULT '{}', capabilities text[] NOT NULL DEFAULT '{}',
    take numeric(10,4) CHECK(take>0), updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE reseller_group_grants (
    tenant_id bigint NOT NULL REFERENCES reseller_tenants(id), group_id bigint NOT NULL REFERENCES groups(id),
    nominated boolean NOT NULL DEFAULT false, selected boolean NOT NULL DEFAULT false,
    excluded boolean NOT NULL DEFAULT false, site_only boolean NOT NULL DEFAULT false,
    take numeric(10,4) CHECK(take>0), legacy_owner_rate boolean NOT NULL DEFAULT false,
    generation bigint NOT NULL DEFAULT 1 CHECK(generation>0),
    PRIMARY KEY(tenant_id,group_id), CHECK (NOT site_only OR nominated)
);
CREATE INDEX reseller_grants_by_group ON reseller_group_grants(group_id,tenant_id);
CREATE TABLE reseller_group_listings (
    tenant_id bigint NOT NULL REFERENCES reseller_tenants(id), group_id bigint NOT NULL REFERENCES groups(id),
    state text NOT NULL CHECK(state IN ('listed','pending','unlisted')),
    confirmed_generation bigint, updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(tenant_id,group_id), CHECK((state='listed')=(confirmed_generation IS NOT NULL))
);
CREATE TABLE reseller_price_rules (
    tenant_id bigint NOT NULL REFERENCES reseller_tenants(id), group_id bigint NOT NULL REFERENCES groups(id),
    unit text NOT NULL CHECK(unit IN ('token','image','request','second')),
    model text NOT NULL DEFAULT '', spec text NOT NULL DEFAULT '',
    kind text NOT NULL CHECK(kind IN ('follow','percent','multiplier','add','fixed')),
    value numeric(24,10) NOT NULL CHECK(value>=0 AND value<1000000),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(tenant_id,group_id,unit,model,spec),
    CHECK (model=lower(btrim(model)) AND spec=lower(btrim(spec)) AND (spec='' OR model<>'')),
    CHECK ((kind IN ('follow','percent') OR (kind='multiplier' AND unit='token' AND value>0 AND value=round(value,4))
        OR (kind IN ('add','fixed') AND unit<>'token')) AND (kind<>'follow' OR value=0))
);
CREATE TABLE reseller_pricing_events (
    id bigserial PRIMARY KEY, tenant_id bigint REFERENCES reseller_tenants(id), group_id bigint REFERENCES groups(id),
    actor_id bigint NOT NULL REFERENCES users(id), action text NOT NULL, reason text NOT NULL,
    before_value jsonb NOT NULL, after_value jsonb NOT NULL, operation_id text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX reseller_pricing_history ON reseller_pricing_events(tenant_id,id DESC);
CREATE TABLE reseller_catalog_operations (
    actor_id bigint NOT NULL REFERENCES users(id), operation_id text NOT NULL,
    fingerprint text NOT NULL, result jsonb NOT NULL, created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(actor_id,operation_id)
);

-- Reconstruct dormant relationships from their actual authorization, never from
-- a stored retail rate or key alone. Keep a pointer only for legacy exceptions.
UPDATE reseller_tenants t SET allocation_mode='selected' FROM users u WHERE u.id=t.owner_id AND u.restrict_public_groups;
INSERT INTO reseller_catalog_groups(group_id,scope)
 SELECT DISTINCT g.id,'selected' FROM groups g JOIN user_allowed_groups a ON a.group_id=g.id
 JOIN reseller_tenants t ON t.owner_id=a.user_id WHERE g.is_exclusive AND g.subscription_type='standard';
INSERT INTO reseller_group_grants(tenant_id,group_id,nominated,selected,legacy_owner_rate)
 SELECT t.id,g.id,g.is_exclusive AND a.user_id IS NOT NULL,
        a.user_id IS NOT NULL AND (u.restrict_public_groups OR g.is_exclusive),r.rate_multiplier IS NOT NULL
 FROM reseller_tenants t JOIN users u ON u.id=t.owner_id CROSS JOIN groups g
 LEFT JOIN user_allowed_groups a ON a.user_id=u.id AND a.group_id=g.id
 LEFT JOIN user_group_rate_multipliers r ON r.user_id=u.id AND r.group_id=g.id
 WHERE g.subscription_type='standard' AND (r.rate_multiplier IS NOT NULL OR a.user_id IS NOT NULL);

CREATE VIEW reseller_group_access AS
 SELECT t.id AS tenant_id,t.owner_id,t.allocation_mode,g.id AS group_id,g.name,g.platform,g.is_exclusive,
    coalesce(c.scope,CASE WHEN g.is_exclusive THEN 'selected' ELSE 'all' END) AS scope,
    coalesce(a.nominated,false) AS nominated,coalesce(a.selected,false) AS selected,
    coalesce(a.excluded,false) AS excluded,coalesce(a.site_only,false) AS site_only,
    coalesce(a.generation,1) AS generation,
    (NOT g.is_exclusive AND NOT u.restrict_public_groups OR ag.user_id IS NOT NULL) AS main_allowed,
    (g.status='active' AND g.deleted_at IS NULL AND g.subscription_type='standard'
      AND (coalesce(c.scope,'all')='all' AND NOT g.is_exclusive OR c.scope='selected' AND coalesce(a.nominated,false))
      AND (NOT g.is_exclusive AND NOT u.restrict_public_groups OR ag.user_id IS NOT NULL OR coalesce(a.site_only,false))
      AND NOT coalesce(a.excluded,false) AND (t.allocation_mode='inherit' OR coalesce(a.selected,false))) IS TRUE AS authorized,
    coalesce(a.take,CASE WHEN a.legacy_owner_rate THEN r.rate_multiplier END,c.take,g.rate_multiplier) AS take,
    CASE WHEN a.take IS NOT NULL THEN 'tenant' WHEN a.legacy_owner_rate AND r.rate_multiplier IS NOT NULL THEN 'legacy'
         WHEN c.take IS NOT NULL THEN 'catalog' ELSE 'group' END AS take_source,
    u.status='active' AND u.deleted_at IS NULL AND u.tenant_id IS NULL AS owner_active,
    t.status='active' AND u.balance>=50 AS serving
 FROM reseller_tenants t JOIN users u ON u.id=t.owner_id CROSS JOIN groups g
 LEFT JOIN reseller_catalog_groups c ON c.group_id=g.id
 LEFT JOIN reseller_group_grants a ON a.tenant_id=t.id AND a.group_id=g.id
 LEFT JOIN user_allowed_groups ag ON ag.user_id=t.owner_id AND ag.group_id=g.id
 LEFT JOIN user_group_rate_multipliers r ON r.user_id=t.owner_id AND r.group_id=g.id;

-- Explicitly snapshot old sellability before any new storefront is opened.
-- Inverted prices remain suspended by the price check, with all overrides intact.
INSERT INTO reseller_group_listings(tenant_id,group_id,state,confirmed_generation)
 SELECT tenant_id,group_id,'listed',1 FROM reseller_current_rates
 UNION SELECT tenant_id,group_id,'listed',generation FROM reseller_group_access WHERE authorized AND NOT owner_active;

CREATE VIEW reseller_editable_rates AS
 SELECT a.*,coalesce(p.retail,a.take) AS legacy_retail,
    CASE d.kind WHEN 'percent' THEN round(a.take*(1+d.value/100),4) WHEN 'follow' THEN a.take
        WHEN 'multiplier' THEN d.value ELSE coalesce(p.retail,a.take) END AS retail,
    (p.retail IS NOT NULL OR d.kind IS NOT NULL OR EXISTS(SELECT 1 FROM reseller_price_rules x
      WHERE x.tenant_id=a.tenant_id AND x.group_id=a.group_id)) AS priced,
    coalesce(l.state='listed' AND l.confirmed_generation=a.generation,false) AS listed,
    CASE WHEN l.state='unlisted' THEN 'unlisted' WHEN l.state='listed' AND l.confirmed_generation=a.generation THEN 'listed' ELSE 'pending' END AS listing
 FROM reseller_group_access a LEFT JOIN reseller_prices p USING(tenant_id,group_id)
 LEFT JOIN reseller_group_listings l USING(tenant_id,group_id)
 LEFT JOIN reseller_price_rules d ON d.tenant_id=a.tenant_id AND d.group_id=a.group_id AND d.unit='token' AND d.model='' AND d.spec=''
 WHERE a.authorized;

-- An eligibility loss outside the distribution screen must also invalidate
-- listing consent. Pausing an owner/store is deliberately not a withdrawal.
CREATE FUNCTION reseller_invalidate_listing(p_tenant bigint,p_group bigint) RETURNS void LANGUAGE plpgsql AS $$
BEGIN
 INSERT INTO reseller_group_grants(tenant_id,group_id,generation) VALUES(p_tenant,p_group,2)
 ON CONFLICT(tenant_id,group_id) DO UPDATE SET generation=reseller_group_grants.generation+1;
 UPDATE reseller_group_listings SET state='pending',confirmed_generation=NULL,updated_at=now()
 WHERE tenant_id=p_tenant AND group_id=p_group AND state='listed';
END $$;
CREATE FUNCTION reseller_recheck_listing() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE item record; gid bigint; uid bigint;
BEGIN
 IF TG_TABLE_NAME='groups' THEN gid:=NEW.id;
 ELSIF TG_TABLE_NAME='users' THEN uid:=NEW.id;
 ELSE uid:=OLD.user_id; gid:=OLD.group_id; END IF;
 FOR item IN SELECT l.tenant_id,l.group_id FROM reseller_group_listings l JOIN reseller_group_access a USING(tenant_id,group_id)
  WHERE l.state='listed' AND NOT a.authorized AND (gid IS NULL OR l.group_id=gid) AND (uid IS NULL OR a.owner_id=uid)
 LOOP PERFORM reseller_invalidate_listing(item.tenant_id,item.group_id); END LOOP;
 RETURN NULL;
END $$;
CREATE TRIGGER reseller_group_eligibility AFTER UPDATE OF status,deleted_at,subscription_type,is_exclusive ON groups
 FOR EACH ROW EXECUTE FUNCTION reseller_recheck_listing();
CREATE TRIGGER reseller_public_restriction AFTER UPDATE OF restrict_public_groups ON users
 FOR EACH ROW EXECUTE FUNCTION reseller_recheck_listing();
CREATE TRIGGER reseller_owner_grant AFTER DELETE OR UPDATE OF user_id,group_id ON user_allowed_groups
 FOR EACH ROW EXECUTE FUNCTION reseller_recheck_listing();

-- Fail the migration transaction on any unexplained change in the old scope.
DO $$ BEGIN
 IF EXISTS ((SELECT tenant_id,group_id,take,retail,priced FROM reseller_current_rates
    EXCEPT SELECT tenant_id,group_id,take,retail,priced FROM reseller_editable_rates WHERE owner_active AND listed)
   UNION ALL (SELECT tenant_id,group_id,take,retail,priced FROM reseller_editable_rates WHERE owner_active AND listed
    EXCEPT SELECT tenant_id,group_id,take,retail,priced FROM reseller_current_rates)) THEN
   RAISE EXCEPTION 'reseller catalog migration differs from legacy grants or rates';
 END IF;
END $$;
