package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/reseller"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/shopspring/decimal"
)

// A hold is a transfer from available to frozen, not revenue. At capture we
// return the whole hold and charge the delivered units under the same locks.
// Rollback undoes both operations, the task transition and the request claim.
func tenantBatchHold(ctx context.Context, tx *sql.Tx, c *service.BatchImageBalanceHoldCommand) (*service.BatchImageBalanceHoldResult, error) {
	q := c.ResellerQuote
	if q == nil || q.CustomerID != c.UserID || q.KeyID != c.APIKeyID || q.TaskKind != "batch" || q.TaskID != c.BatchID || q.Version == "" || len(q.Cards) != 1 {
		return nil, reseller.ErrMeter
	}
	var owner int64
	if err := tx.QueryRowContext(ctx, `SELECT owner_id FROM reseller_tenants WHERE id=$1 FOR UPDATE`, q.TenantID).Scan(&owner); err != nil {
		return nil, err
	}
	if owner != q.OwnerID {
		return nil, reseller.ErrDenied
	}
	raw, err := json.Marshal(q)
	if err != nil {
		return nil, err
	}
	var jobCount, success int
	var account int64
	if err = tx.QueryRowContext(ctx, `SELECT j.item_count,j.success_count,j.account_id FROM batch_image_jobs j JOIN api_keys k ON k.id=j.api_key_id AND k.user_id=j.user_id
 WHERE j.batch_id=$1 AND j.user_id=$2 AND j.api_key_id=$3 AND j.reseller_quote=$4::jsonb AND k.tenant_id=$5 AND j.hold_amount=$6 AND j.model=$7 FOR UPDATE OF j`, c.BatchID, c.UserID, c.APIKeyID, string(raw), q.TenantID, c.HoldAmount, c.Model).Scan(&jobCount, &success, &account); err != nil {
		return nil, err
	}
	if c.RequestID == service.BatchImageHoldRequestID(c.BatchID) {
		if _, err = tx.ExecContext(ctx, `INSERT INTO reseller_task_quotes(tenant_id,customer_id,api_key_id,group_id,kind,task_id,account_id,pricing_version,snapshot)
   VALUES($1,$2,$3,$4,'batch',$5,$6,$7,$8)`, q.TenantID, c.UserID, c.APIKeyID, q.GroupID, c.BatchID, account, q.Version, string(raw)); err != nil {
			return nil, err
		}
		return reserveUsageBillingBatchImageBalance(ctx, tx, c)
	}
	var state string
	err = tx.QueryRowContext(ctx, `SELECT state FROM reseller_task_quotes WHERE kind='batch' AND task_id=$1 AND api_key_id=$2 AND tenant_id=$3 AND snapshot=$4::jsonb FOR UPDATE`, c.BatchID, c.APIKeyID, q.TenantID, string(raw)).Scan(&state)
	if errors.Is(err, sql.ErrNoRows) && c.RequestID == service.BatchImageReleaseRequestID(c.BatchID) {
		held, e := batchImageHoldClaimExists(ctx, tx, service.BatchImageHoldRequestID(c.BatchID), c.APIKeyID)
		if e == nil && !held {
			return &service.BatchImageBalanceHoldResult{}, nil
		}
	}
	if err != nil || state != "accepted" && state != "review" {
		return nil, reseller.ErrMeter
	}
	if c.RequestID == service.BatchImageReleaseRequestID(c.BatchID) || c.SuccessCount == 0 {
		if success != 0 || c.ActualAmount != 0 {
			return nil, reseller.ErrMeter
		}
		if _, err = tx.ExecContext(ctx, `UPDATE reseller_task_quotes SET state='released',updated_at=now() WHERE kind='batch' AND task_id=$1 AND api_key_id=$2 AND tenant_id=$3`, c.BatchID, c.APIKeyID, q.TenantID); err != nil {
			return nil, err
		}
		return releaseUsageBillingBatchImageBalance(ctx, tx, c)
	}
	if c.RequestID != service.BatchImageCaptureRequestID(c.BatchID) || success != c.SuccessCount || success <= 0 || success > jobCount {
		return nil, reseller.ErrMeter
	}
	line, err := q.FrozenLine(q.Model, reseller.Image, q.Cards[0].Spec, success)
	if err != nil {
		return nil, err
	}
	settled := *q
	settled.Lines = []reseller.Line{line}
	charge, err := settled.Calculate(settled.Lines)
	if err != nil {
		return nil, err
	}
	if !charge.Debit.Equal(decimal.NewFromFloat(c.ActualAmount).Round(8)) || charge.Debit.GreaterThan(decimal.NewFromFloat(c.HoldAmount).Round(8)) {
		return nil, service.ErrBatchImageSettlementCostExceedsHold
	}
	held, err := batchImageHoldClaimExists(ctx, tx, service.BatchImageHoldRequestID(c.BatchID), c.APIKeyID)
	if err != nil {
		return nil, err
	}
	if !held {
		return nil, reseller.ErrMeter
	}
	res, err := releaseUsageBillingBatchImageBalance(ctx, tx, c)
	if err != nil {
		return nil, err
	}
	balance, err := reseller.ApplySettlement(ctx, tx, settled, c.UserID, c.APIKeyID, c.RequestID, c.Model, charge.Base.InexactFloat64())
	if err != nil {
		return nil, err
	}
	res.NewBalance = &balance
	var quota, limits bool
	if err = tx.QueryRowContext(ctx, `SELECT quota>0,rate_limit_5h>0 OR rate_limit_1d>0 OR rate_limit_7d>0 FROM api_keys WHERE id=$1`, c.APIKeyID).Scan(&quota, &limits); err != nil {
		return nil, err
	}
	if quota {
		if _, err = incrementUsageBillingAPIKeyQuota(ctx, tx, c.APIKeyID, c.ActualAmount); err != nil {
			return nil, err
		}
	}
	if limits {
		if err = incrementUsageBillingAPIKeyRateLimit(ctx, tx, c.APIKeyID, c.ActualAmount); err != nil {
			return nil, err
		}
	}
	return res, nil
}
