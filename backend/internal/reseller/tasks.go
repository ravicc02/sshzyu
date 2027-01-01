package reseller

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// Only middleware creates a lookup, from a matched read route. Never accept
// this as a caller-supplied query flag or as an exemption on generation routes.
type Lookup struct{ Kind, ID string }
type specKey struct{}

func WithRequestSpec(ctx context.Context, s string) context.Context {
	return context.WithValue(ctx, specKey{}, s)
}
func RequestSpec(ctx context.Context) string { v, _ := ctx.Value(specKey{}).(string); return v }

type lookupKey struct{}

func WithLookup(ctx context.Context, l Lookup) context.Context {
	return context.WithValue(ctx, lookupKey{}, l)
}
func TaskLookup(ctx context.Context) Lookup { l, _ := ctx.Value(lookupKey{}).(Lookup); return l }

type Task struct {
	Quote    Quote
	Account  int64
	Metadata json.RawMessage
	State    string
}

func (s *Store) SaveTask(ctx context.Context, q Quote, account int64, metadata any) error {
	if s == nil || q.TenantID <= 0 || ID(ctx) != q.TenantID || q.CustomerID <= 0 || q.KeyID <= 0 || q.GroupID <= 0 || q.Version == "" || len(q.Cards) == 0 || q.TaskID == "" || q.Model == "" || q.TaskKind == "video" && account <= 0 {
		return ErrMeter
	}
	payload, err := json.Marshal(q)
	if err != nil {
		return err
	}
	data, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	bounded, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	res, err := s.DB.ExecContext(bounded, `INSERT INTO reseller_task_quotes(tenant_id,customer_id,api_key_id,group_id,kind,task_id,account_id,pricing_version,snapshot,metadata)
 SELECT $1,$2,$3,$4,$5,$6,$7,$8,$9,$10 FROM api_keys k WHERE k.id=$3 AND k.user_id=$2 AND k.tenant_id=$1
 ON CONFLICT(kind,task_id,api_key_id) DO UPDATE SET updated_at=reseller_task_quotes.updated_at
 WHERE reseller_task_quotes.snapshot=excluded.snapshot AND reseller_task_quotes.metadata=excluded.metadata AND reseller_task_quotes.account_id IS NOT DISTINCT FROM excluded.account_id`, q.TenantID, q.CustomerID, q.KeyID, q.GroupID, q.TaskKind, q.TaskID, Ref(account), q.Version, string(payload), string(data))
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return ErrMeter
	}
	return nil
}
func (s *Store) LoadTask(ctx context.Context, kind, id string, uid, kid int64) (Task, error) {
	var task Task
	var raw, meta []byte
	var gid int64
	var ver string
	tid := ID(ctx)
	if s == nil || tid <= 0 || kid <= 0 || uid <= 0 || strings.TrimSpace(id) == "" {
		return task, ErrDenied
	}
	err := s.DB.QueryRowContext(ctx, `SELECT j.snapshot,j.metadata,coalesce(j.account_id,0),j.state,j.group_id,j.pricing_version
 FROM reseller_task_quotes j JOIN api_keys k ON k.id=j.api_key_id AND k.tenant_id=j.tenant_id AND k.user_id=j.customer_id AND k.deleted_at IS NULL
 JOIN users u ON u.id=k.user_id AND u.tenant_id=j.tenant_id AND u.status='active' AND u.deleted_at IS NULL
 JOIN reseller_tenants t ON t.id=j.tenant_id AND t.status<>'sealed' JOIN users o ON o.id=t.owner_id AND o.deleted_at IS NULL AND o.status='active'
 WHERE j.kind=$1 AND j.task_id=$2 AND j.tenant_id=$3 AND j.customer_id=$4 AND j.api_key_id=$5
 AND k.status IN ('active','quota_exhausted') AND (k.expires_at IS NULL OR k.expires_at>now())`, kind, id, tid, uid, kid).Scan(&raw, &meta, &task.Account, &task.State, &gid, &ver)
	if errors.Is(err, sql.ErrNoRows) {
		return task, ErrMissing
	}
	if err != nil {
		return task, err
	}
	task.Metadata = meta
	q := &task.Quote
	if json.Unmarshal(raw, q) != nil || q.CustomerID != uid || q.KeyID != kid || q.TenantID != tid || q.GroupID != gid || q.Version != ver || q.TaskKind != kind || q.TaskID != id || q.Model == "" || len(q.Cards) == 0 {
		return task, ErrMeter
	}
	return task, nil
}
func settleTask(ctx context.Context, tx *sql.Tx, q Quote, request string) error {
	// The task and the wallet share a transaction. A second poll with another
	// payload or request id cannot debit this task a second time.
	res, err := tx.ExecContext(ctx, `UPDATE reseller_task_quotes SET state='settled',request_id=$1,updated_at=now(),review_reason=NULL
 WHERE tenant_id=$2 AND customer_id=$3 AND api_key_id=$4 AND group_id=$5 AND kind=$6 AND task_id=$7 AND pricing_version=$8 AND state IN ('accepted','review')`, request, q.TenantID, q.CustomerID, q.KeyID, q.GroupID, q.TaskKind, q.TaskID, q.Version)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return ErrMeter
	}
	return nil
}
func (s *Store) TaskState(ctx context.Context, q Quote, state, reason string) error {
	if s == nil || q.TaskID == "" || state != "released" && state != "review" {
		return ErrMeter
	}
	bounded, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	_, err := s.DB.ExecContext(bounded, `UPDATE reseller_task_quotes SET state=$1,review_reason=$2,updated_at=now()
 WHERE tenant_id=$3 AND customer_id=$4 AND api_key_id=$5 AND group_id=$6 AND kind=$7 AND task_id=$8 AND pricing_version=$9 AND state IN ('accepted','review')`, state, reason, q.TenantID, q.CustomerID, q.KeyID, q.GroupID, q.TaskKind, q.TaskID, q.Version)
	return err
}
func (s *Store) ReportPriceIssue(ctx context.Context, q Quote, card Card, reason string) error {
	if s == nil || q.TenantID <= 0 || q.OwnerID <= 0 {
		return ErrDenied
	}
	customer := int64(0)
	if q.CustomerRate != nil {
		customer = q.CustomerID
	}
	return transaction(ctx, s.DB, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO reseller_pricing_issues(tenant_id,group_id,customer_id,model,spec,unit,version,reason)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT DO NOTHING`, q.TenantID, q.GroupID, customer, card.Model, card.Spec, card.Unit, Digest([]any{q.Take, q.Legacy, q.Rules, q.CustomerRate, card}), reason)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil
		}
		return notice(ctx, tx, q.OwnerID, q.OwnerID, "分组报价需处理", card.Model+" "+card.Spec+" · "+reason+" 请前往分组与定价核对。")
	})
}
