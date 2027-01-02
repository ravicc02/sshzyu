package reseller

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

type SaleMeter struct{ Unit, Quantity, Spec string }

func (s *Store) SaleMeters(ctx context.Context, uid int64, ids []int64) (map[int64]SaleMeter, error) {
	tid := ID(ctx)
	if tid <= 0 || uid <= 0 {
		return nil, ErrDenied
	}
	raw, err := json.Marshal(ids)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT l.id,s.unit,trim_scale(s.quantity)::text,s.spec FROM usage_logs l
 JOIN reseller_settlements s ON s.tenant_id=l.tenant_id AND s.customer_id=l.user_id AND s.api_key_id=l.api_key_id AND s.request_id=l.request_id
 WHERE l.tenant_id=$1 AND l.user_id=$2 AND l.id IN (SELECT value::bigint FROM jsonb_array_elements_text($3::jsonb)) AND s.quantity IS NOT NULL`, tid, uid, string(raw))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]SaleMeter{}
	for rows.Next() {
		var id int64
		var m SaleMeter
		if err = rows.Scan(&id, &m.Unit, &m.Quantity, &m.Spec); err != nil {
			return nil, err
		}
		out[id] = m
	}
	return out, rows.Err()
}

// All customer and inventory reads are bound to an owner-derived tenant ID.
// Admin list routes are the only callers passing zero for an aggregate query.
type Row = map[string]any

func query(ctx context.Context, db *sql.DB, statement string, args ...any) ([]Row, error) {
	rows, err := db.QueryContext(ctx, statement, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Row{}
	for rows.Next() {
		var raw []byte
		var row Row
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(raw, &row); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

const summarySQL = `SELECT jsonb_build_object(
 'id',t.id,'ownerId',u.id,'name',coalesce(nullif(u.username,''),u.email),'email',u.email,'brandName',coalesce(nullif(t.brand->>'name',''),nullif(u.username,''),'我的店铺'),
 'opened',t.opened_at,'fee',t.opening_fee,'method',CASE WHEN t.opened_by=t.owner_id THEN '自助开通' ELSE '管理员代开' END,
 'balance',u.balance,'minimum',50,'distribution',t.distribution,'manualStatus',t.status,
 'status',CASE WHEN t.status<>'active' THEN t.status WHEN u.status<>'active' OR u.balance<50 THEN 'paused' ELSE 'active' END,
 'domain',coalesce((SELECT d.host FROM reseller_domains d WHERE d.tenant_id=t.id AND d.verified_at IS NOT NULL ORDER BY d.verified_at DESC LIMIT 1),''),
 'prepaid',cust.prepaid,'customers',cust.n,'added',cust.added,'lowStock',stock.low,
 'todayDebit',cons.today_debit,'todayUsage',cons.today_official,'daily',cons.daily,'monthlyDistribution',cons.monthly,
 'pending',coalesce((SELECT sum(amount) FROM reseller_funds WHERE tenant_id=t.id AND status='pending'),0))
 FROM reseller_tenants t JOIN users u ON u.id=t.owner_id AND u.tenant_id IS NULL AND u.deleted_at IS NULL
 CROSS JOIN LATERAL (SELECT count(*) n,coalesce(sum(c.balance),0) prepaid,count(*) FILTER(WHERE c.created_at>=date_trunc('day',now(),'Asia/Shanghai')) added FROM users c WHERE c.tenant_id=t.id AND c.deleted_at IS NULL) cust
 CROSS JOIN LATERAL (SELECT count(*) FILTER (WHERE available<20) low FROM
  (SELECT f,count(rc.id) available FROM unnest(ARRAY[1,5,10,50,100]) f LEFT JOIN redeem_codes rc ON rc.tenant_id=t.id AND rc.value=f AND rc.status='unused' AND rc.sold_at IS NULL GROUP BY f) inv) stock
 CROSS JOIN LATERAL (SELECT coalesce(sum(debit) FILTER(WHERE created_at>=date_trunc('day',now(),'Asia/Shanghai')),0) today_debit,
 coalesce(sum(official) FILTER(WHERE created_at>=date_trunc('day',now(),'Asia/Shanghai')),0) today_official,
 coalesce(sum(debit) FILTER(WHERE created_at>=date_trunc('day',now(),'Asia/Shanghai')-interval '6 days'),0)/7 daily,
 coalesce(sum(margin) FILTER(WHERE created_at>=date_trunc('month',now(),'Asia/Shanghai')),0) monthly FROM reseller_settlements WHERE tenant_id=t.id) cons
 WHERE ($1::bigint=0 OR t.id=$1) ORDER BY t.opened_at DESC,t.id DESC`

func (s *Store) List(ctx context.Context) ([]Row, error) { return query(ctx, s.DB, summarySQL, 0) }
func (s *Store) Account(ctx context.Context, uid int64) (Row, error) {
	return s.account(ctx, uid, false)
}
func (s *Store) Summary(ctx context.Context, uid int64) (Row, error) {
	return s.account(ctx, uid, true)
}
func (s *Store) account(ctx context.Context, uid int64, light bool) (Row, error) {
	var tid int64
	var balance float64
	err := s.DB.QueryRowContext(ctx, `SELECT u.balance,coalesce(t.id,0) FROM users u LEFT JOIN reseller_tenants t ON t.owner_id=u.id WHERE u.id=$1 AND u.tenant_id IS NULL AND u.deleted_at IS NULL AND u.status='active'`, uid).Scan(&balance, &tid)
	if err != nil {
		return nil, err
	}
	out := Row{"balance": balance, "fee": Fee, "minimum": Minimum, "tenant": nil}
	if light {
		if tid > 0 {
			out["tenant"] = Row{"id": tid}
		}
		return out, nil
	}
	if tid > 0 {
		t, err := s.Detail(ctx, tid)
		if err != nil {
			return nil, err
		}
		out["tenant"] = t
	} else {
		groups, err := s.ProspectiveGroups(ctx, uid)
		if err != nil {
			return nil, err
		}
		out["groups"] = groups
	}
	return out, nil
}
func (s *Store) ProspectiveGroups(ctx context.Context, uid int64) ([]Row, error) {
	return query(ctx, s.DB, `SELECT jsonb_build_object('id',g.id,'name',g.name,'platform',g.platform,'take',coalesce(d.take,g.rate_multiplier),'retail',coalesce(d.take,g.rate_multiplier),'priced',false,'listed',false,'available',coalesce(d.take,g.rate_multiplier)>0,'weekly',0)
 FROM users u CROSS JOIN groups g LEFT JOIN reseller_catalog_groups d ON d.group_id=g.id
 WHERE u.id=$1 AND u.tenant_id IS NULL AND u.deleted_at IS NULL AND u.status='active' AND g.status='active' AND g.deleted_at IS NULL
 AND g.subscription_type='standard' AND NOT g.is_exclusive AND coalesce(d.scope,'all')='all' AND
 (NOT u.restrict_public_groups OR EXISTS(SELECT 1 FROM user_allowed_groups a WHERE a.user_id=u.id AND a.group_id=g.id)) ORDER BY g.id`, uid)
}
func (s *Store) Candidates(ctx context.Context, term string) ([]Row, error) {
	return query(ctx, s.DB, `SELECT jsonb_build_object('id',u.id,'name',coalesce(nullif(u.username,''),u.email),'email',u.email,'balance',u.balance) FROM users u WHERE u.tenant_id IS NULL AND u.deleted_at IS NULL AND u.status='active' AND NOT EXISTS (SELECT 1 FROM reseller_tenants t WHERE t.owner_id=u.id) AND (u.username ILIKE '%'||$1||'%' OR u.email ILIKE '%'||$1||'%') ORDER BY u.id DESC LIMIT 50`, term)
}

const groupsSQL = `SELECT jsonb_build_object('id',r.group_id,'name',r.name,'platform',r.platform,'take',r.take,'retail',r.retail,'priced',r.priced,'listing',r.listing,'listed',r.listed,'takeSource',r.take_source,'available',r.retail>=r.take AND r.take>0,'weekly',coalesce((SELECT sum(official) FROM reseller_settlements s WHERE s.tenant_id=r.tenant_id AND s.group_id=r.group_id AND s.created_at>=now()-interval '7 days'),0)) FROM reseller_editable_rates r WHERE r.tenant_id=$1 ORDER BY r.group_id`
const domainsSQL = `SELECT jsonb_build_object('host',host,'bound',created_at,'expires',expires_at,'token',challenge,'status',CASE WHEN verified_at IS NULL THEN 'pending' WHEN expires_at IS NULL OR expires_at<=now() THEN 'issuing' ELSE 'active' END) FROM reseller_domains WHERE tenant_id=$1 ORDER BY created_at`
const usageSQL = `SELECT jsonb_build_object('id',s.id,'time',s.created_at,'request',s.request_id,'user',s.customer_id,'customer',c.email, 'model',s.model,'unit',s.unit,'spec',s.spec,'billingModel',s.billing_model,'kind',s.charge_kind,'quantity',s.quantity::text,'version',s.pricing_version,'grantConsumed',s.grant_consumed,'ownerDebit',s.debit-s.grant_consumed,'official',s.official,'take',s.take,'retail',s.retail,'retailCost',s.debit,'debit',s.debit,'cost',s.cost,'margin',s.margin) FROM reseller_settlements s JOIN users c ON c.id=s.customer_id AND c.tenant_id=s.tenant_id WHERE s.tenant_id=$1 ORDER BY s.id DESC`
const customersSQL = `SELECT jsonb_build_object('id',c.id,'email',c.email,'name',c.username,'joined',c.created_at,'lastActive',c.last_active_at,'lastLogin',c.last_login_at,'status',c.status,'balance',c.balance,'grantOutstanding',c.reseller_grant_outstanding,'recharged',c.total_recharged,'concurrency',c.concurrency,'rpm',c.rpm_limit,'notes',c.notes,'signupSource',c.signup_source,'totp',c.totp_enabled,'keys',(SELECT count(*) FROM api_keys k WHERE k.tenant_id=c.tenant_id AND k.user_id=c.id AND k.deleted_at IS NULL),'requests',(SELECT count(*) FROM usage_logs l WHERE l.tenant_id=c.tenant_id AND l.user_id=c.id),'spent',coalesce((SELECT sum(debit) FROM reseller_settlements st WHERE st.customer_id=c.id AND st.tenant_id=c.tenant_id),0)) FROM users c WHERE c.tenant_id=$1 AND c.deleted_at IS NULL ORDER BY c.id DESC`
const redemptionsSQL = `SELECT jsonb_build_object('id',rc.id,'time',rc.used_at,'user',u.id,'customer',u.email,'code',right(rc.code,6),'value',rc.value) FROM redeem_codes rc JOIN users u ON u.id=rc.used_by AND u.tenant_id=rc.tenant_id WHERE rc.tenant_id=$1 AND rc.status='used' ORDER BY rc.used_at DESC`
const changesSQL = `SELECT jsonb_build_object('time',r.created_at,'group',g.name,'before',r.old_rate,'after',r.new_rate) FROM reseller_rate_changes r JOIN groups g ON r.group_id=g.id WHERE r.tenant_id=$1 ORDER BY r.id DESC`
const fundsSQL = `SELECT jsonb_build_object('id',f.id,'time',f.created_at,'action',f.action,'amount',f.amount,'method',f.method,'status',f.status,'handled',f.handled_at,'remark',f.remark) FROM reseller_funds f WHERE f.tenant_id=$1 ORDER BY f.id DESC`
const codesSQL = `SELECT jsonb_build_object('id',c.id,'code',CASE WHEN $3::boolean AND c.status='unused' THEN c.code ELSE '•••• '||right(c.code,6) END,'state',CASE WHEN c.status='used' THEN 'redeemed' WHEN c.status<>'unused' THEN 'void' ELSE 'stock' END,'batch',c.reseller_batch,'issued',c.created_at,'allocated',c.tenant_id,'face',c.value,'customer',coalesce(u.email,''),'used',c.used_at) FROM redeem_codes c LEFT JOIN users u ON u.id=c.used_by AND u.tenant_id=c.tenant_id WHERE c.tenant_id IS NOT NULL AND ($1::bigint=0 OR c.tenant_id=$1) AND ($2::text='' OR c.reseller_batch=$2) ORDER BY c.id DESC`

func (s *Store) Codes(ctx context.Context, tid int64, batch string, full bool) ([]Row, error) {
	return query(ctx, s.DB, codesSQL, tid, batch, full)
}
func (s *Store) Detail(ctx context.Context, tid int64) (Row, error) {
	if tid <= 0 {
		return nil, ErrMissing
	}
	rows, err := query(ctx, s.DB, summarySQL, tid)
	if err != nil {
		return nil, err
	}
	if len(rows) != 1 {
		return nil, ErrMissing
	}
	out := rows[0]
	var raw []byte
	if err = s.DB.QueryRowContext(ctx, `SELECT brand FROM reseller_tenants WHERE id=$1`, tid).Scan(&raw); err != nil {
		return nil, err
	}
	out["brand"] = json.RawMessage(raw)
	for key, statement := range map[string]string{"groups": groupsSQL, "domains": domainsSQL, "usage": usageSQL, "clients": customersSQL, "redemptions": redemptionsSQL, "changes": changesSQL, "funds": fundsSQL} {
		items, err := query(ctx, s.DB, statement, tid)
		if err != nil {
			return nil, err
		}
		out[key] = items
	}
	out["codes"], err = s.Codes(ctx, tid, "", false)
	return out, err
}
func (s *Store) Stats(ctx context.Context, start, end string) ([]Row, error) {
	if start == "" {
		start = "1970-01-01"
	}
	if end == "" {
		end = "9999-12-31"
	}
	a, e1 := time.Parse("2006-01-02", start)
	b, e2 := time.Parse("2006-01-02", end)
	if e1 != nil || e2 != nil || b.Before(a) {
		return nil, invalid("日期范围无效。")
	}
	return query(ctx, s.DB, `WITH period AS (SELECT $1::date::timestamp AT TIME ZONE 'Asia/Shanghai' start_at, ($2::date+1)::timestamp AT TIME ZONE 'Asia/Shanghai' end_at)
 SELECT jsonb_build_object('id',t.id,'name',coalesce(nullif(u.username,''),u.email),'domain',coalesce((SELECT d.host FROM reseller_domains d WHERE d.tenant_id=t.id AND d.verified_at IS NOT NULL ORDER BY d.verified_at DESC LIMIT 1),''),
 'customers',(SELECT count(*) FROM users c WHERE c.tenant_id=t.id AND c.deleted_at IS NULL),'requests',cons.n,'debit',cons.debit,'distributed',cons.margin,'issued',inv.issued,'redeemed',inv.redeemed)
 FROM reseller_tenants t JOIN users u ON u.id=t.owner_id CROSS JOIN period p
 CROSS JOIN LATERAL (SELECT count(*) n, coalesce(sum(debit),0) debit,coalesce(sum(margin),0) margin FROM reseller_settlements WHERE tenant_id=t.id AND created_at>=p.start_at AND created_at<p.end_at) cons
 CROSS JOIN LATERAL (SELECT coalesce(sum(value),0) issued,coalesce(sum(value) FILTER(WHERE used_at<p.end_at),0) redeemed FROM redeem_codes WHERE tenant_id=t.id AND created_at>=p.start_at AND created_at<p.end_at) inv
 ORDER BY cons.debit DESC,t.id`, start, end)
}
func (s *Store) Customer(ctx context.Context, tid, uid int64) (Row, error) {
	return s.CustomerPage(ctx, tid, uid, 100, 0)
}

// CustomerPage is the customer detail read: profile, masked keys, usage,
// settlements, balance transfers, management events and per-group rates.
// List sections share one limit/offset page (limit clamped to 1..500).
// Key material is only ever returned masked; passwords and TOTP secrets
// are never selected.
func (s *Store) CustomerPage(ctx context.Context, tid, uid int64, limit, offset int) (Row, error) {
	result := Row{}
	if tid <= 0 || uid <= 0 {
		return nil, ErrDenied
	}
	if limit < 1 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	if offset < 0 {
		offset = 0
	}
	var raw []byte
	err := s.DB.QueryRowContext(ctx, `SELECT jsonb_build_object('id',c.id,'tenant_id',c.tenant_id,'email',c.email,'username',c.username,'notes',c.notes,'role',c.role,'balance',c.balance,'grant_outstanding',c.reseller_grant_outstanding,'frozen_balance',c.frozen_balance,'total_recharged',c.total_recharged,'status',c.status,'concurrency',c.concurrency,'rpm_limit',c.rpm_limit,'created_at',c.created_at,'updated_at',c.updated_at,'last_login_at',c.last_login_at,'last_active_at',c.last_active_at,'signup_source',c.signup_source,'totp_enabled',c.totp_enabled,'balance_notify_enabled',c.balance_notify_enabled,'balance_notify_threshold',c.balance_notify_threshold) FROM users c WHERE id=$1 AND tenant_id=$2 AND deleted_at IS NULL`, uid, tid).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrMissing
	}
	if err != nil {
		return nil, err
	}
	result["user"] = json.RawMessage(raw)
	for key, statement := range map[string]string{
		"keys":        `SELECT jsonb_build_object('id',k.id,'name',k.name,'masked_key',CASE WHEN length(k.key)>12 THEN left(k.key,6)||'…'||right(k.key,4) ELSE '••••' END,'group_id',k.group_id,'group_name',coalesce(g.name,''),'status',k.status,'last_used_at',k.last_used_at,'created_at',k.created_at,'expires_at',k.expires_at,'quota',k.quota,'quota_used',k.quota_used,'rate_limit_5h',k.rate_limit_5h,'rate_limit_1d',k.rate_limit_1d,'rate_limit_7d',k.rate_limit_7d) FROM api_keys k LEFT JOIN groups g ON g.id=k.group_id WHERE k.tenant_id=$1 AND k.user_id=$2 AND k.deleted_at IS NULL ORDER BY k.id DESC LIMIT $3 OFFSET $4`,
		"usage":       `SELECT jsonb_build_object('id',id,'time',created_at,'model',model,'group_id',group_id,'api_key_id',api_key_id,'input_tokens',input_tokens,'output_tokens',output_tokens,'actual_cost',actual_cost,'duration_ms',duration_ms,'ip_address',ip_address) FROM usage_logs WHERE tenant_id=$1 AND user_id=$2 ORDER BY id DESC LIMIT $3 OFFSET $4`,
		"settlements": `SELECT jsonb_build_object('id',id,'time',created_at,'request',request_id,'api_key_id',api_key_id,'group_id',group_id,'model',model,'unit',unit,'spec',spec,'quantity',quantity::text,'kind',charge_kind,'official',official,'take',take,'retail',retail,'debit',debit,'cost',cost,'margin',margin,'grant_consumed',grant_consumed) FROM reseller_settlements WHERE tenant_id=$1 AND customer_id=$2 ORDER BY id DESC LIMIT $3 OFFSET $4`,
		"transfers":   `SELECT jsonb_build_object('id',id,'time',created_at,'direction',direction,'amount',amount,'remark',remark,'actor_id',actor_id,'owner_balance_after',owner_balance_after,'customer_balance_after',customer_balance_after,'grant_outstanding_after',grant_outstanding_after) FROM reseller_customer_transfers WHERE tenant_id=$1 AND customer_id=$2 ORDER BY id DESC LIMIT $3 OFFSET $4`,
		"events":      `SELECT jsonb_build_object('id',id,'time',created_at,'action',action,'actor_id',actor_id,'details',details) FROM reseller_customer_events WHERE tenant_id=$1 AND customer_id=$2 ORDER BY id DESC LIMIT $3 OFFSET $4`,
	} {
		items, err := query(ctx, s.DB, statement, tid, uid, limit, offset)
		if err != nil {
			return nil, err
		}
		result[key] = items
	}
	// Group rates are the full pricing picture for this customer, not a page.
	rates, err := query(ctx, s.DB, `SELECT jsonb_build_object('group_id',r.group_id,'name',r.name,'platform',r.platform,'take',r.take,'retail',r.retail,'customer_rate',cr.rate_multiplier,'effective_rate',coalesce(cr.rate_multiplier,r.retail),'listed',r.listed,'advanced',EXISTS(SELECT 1 FROM reseller_price_rules p WHERE p.tenant_id=r.tenant_id AND p.group_id=r.group_id),'available',r.listed AND coalesce(cr.rate_multiplier,r.retail)>=r.take AND r.take>0) FROM reseller_editable_rates r LEFT JOIN user_group_rate_multipliers cr ON cr.user_id=$2 AND cr.group_id=r.group_id WHERE r.tenant_id=$1 ORDER BY r.group_id`, tid, uid)
	if err != nil {
		return nil, err
	}
	result["groupRates"] = rates
	result["limit"] = limit
	result["offset"] = offset
	return result, nil
}
