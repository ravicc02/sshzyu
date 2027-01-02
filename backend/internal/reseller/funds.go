package reseller

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/shopspring/decimal"
)

// ApplySettlement runs inside the gateway's existing request-id claim. It must
// never use the main-site fallback that permits an overdraft. The quote was
// captured when the request was authenticated, before contacting the upstream.
func ApplySettlement(ctx context.Context, tx *sql.Tx, q Quote, uid, kid int64, request, model string, official float64) (float64, error) {
	if q.TenantID <= 0 || q.Take.Sign() <= 0 || q.CustomerID != uid || q.KeyID != kid || q.GroupID <= 0 || q.Version == "" || official < 0 || request == "" {
		return 0, ErrPrice
	}
	owner, _, err := lockTenant(ctx, tx, q.TenantID)
	if err != nil {
		return 0, err
	}
	if owner != q.OwnerID {
		return 0, ErrDenied
	}
	charge, err := q.Charge(official, model)
	if err != nil {
		return 0, err
	}
	debit, cost, margin := charge.Debit, charge.Cost, charge.Margin
	if uid == owner {
		// Owner self-use at take price: one debit from the main wallet,
		// zero margin, no distribution credit, no second customer debit.
		if !margin.IsZero() || !debit.Equal(cost) {
			return 0, ErrPrice
		}
		if q.TaskID != "" {
			if err = settleTask(ctx, tx, q, request); err != nil {
				return 0, err
			}
		}
		var remaining decimal.Decimal
		err = tx.QueryRowContext(ctx, `UPDATE users SET balance=balance-$1,updated_at=now()
 WHERE id=$2 AND tenant_id IS NULL AND deleted_at IS NULL AND balance >= $1
 AND EXISTS (SELECT 1 FROM api_keys k WHERE k.id=$3 AND k.user_id=$2 AND k.tenant_id IS NULL) RETURNING balance`, debit, owner, kid).Scan(&remaining)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrBalance
		}
		if err != nil {
			return 0, err
		}
		kind := "amount"
		var take, retail any
		if charge.Multiplier != nil {
			kind = "rate"
			take = q.Take
			retail = *charge.Multiplier
		}
		snapshot, err := json.Marshal(q)
		if err != nil {
			return 0, err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO reseller_settlements(tenant_id,customer_id,api_key_id,request_id,group_id,model,official,take,retail,debit,cost,margin,grant_consumed,pricing_version,pricing_snapshot,unit,spec,quantity,billing_model,charge_kind)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,0,$13,$14,$15,$16,$17,$18,$19)`, q.TenantID, uid, kid, request, q.GroupID, model, charge.Base, take, retail, debit, cost, margin, q.Version, string(snapshot), charge.Unit, charge.Spec, charge.Quantity, charge.Model, kind); err != nil {
			return 0, err
		}
		return remaining.InexactFloat64(), nil
	}
	if q.TaskID != "" {
		if err = settleTask(ctx, tx, q, request); err != nil {
			return 0, err
		}
	}
	// Balance the owner granted from the main wallet was already paid for at
	// grant time; consuming it here offsets the main-wallet debit instead of
	// charging the owner twice. Redeem-code balance has no outstanding grant,
	// so it keeps the original behaviour. The tenant lock serializes grants,
	// clawbacks and settlements, so this read cannot race another writer.
	var outstanding decimal.Decimal
	err = tx.QueryRowContext(ctx, `SELECT reseller_grant_outstanding FROM users WHERE id=$1 AND tenant_id=$2 AND deleted_at IS NULL FOR UPDATE`, uid, q.TenantID).Scan(&outstanding)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrDenied
	}
	if err != nil {
		return 0, err
	}
	consumed := grantConsumed(debit, outstanding)
	ownerDebit := debit.Sub(consumed)
	// All reseller writes serialize on the tenant. Changes to the owner's regular
	// wallet serialize on the same users row as normal Sub billing and top-ups.
	var mainBalance decimal.Decimal
	err = tx.QueryRowContext(ctx, `UPDATE users SET balance=balance-$1,updated_at=now()
 WHERE id=$2 AND tenant_id IS NULL AND deleted_at IS NULL AND balance >= 50 AND balance >= $1 RETURNING balance`, ownerDebit, owner).Scan(&mainBalance)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrBalance
	}
	if err != nil {
		return 0, err
	}
	var remaining float64
	err = tx.QueryRowContext(ctx, `UPDATE users SET balance=balance-$1,reseller_grant_outstanding=reseller_grant_outstanding-$5,updated_at=now()
 WHERE id=$2 AND tenant_id=$3 AND deleted_at IS NULL AND balance>=$1 AND reseller_grant_outstanding>=$5
 AND EXISTS (SELECT 1 FROM api_keys k WHERE k.id=$4 AND k.user_id=$2 AND k.tenant_id=$3) RETURNING balance`, debit, uid, q.TenantID, kid, consumed).Scan(&remaining)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrBalance
	}
	if err != nil {
		return 0, err
	}
	kind := "amount"
	var take, retail any
	if charge.Multiplier != nil {
		kind = "rate"
		take = q.Take
		retail = *charge.Multiplier
	}
	snapshot, err := json.Marshal(q)
	if err != nil {
		return 0, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO reseller_settlements(tenant_id,customer_id,api_key_id,request_id,group_id,model,official,take,retail,debit,cost,margin,grant_consumed,pricing_version,pricing_snapshot,unit,spec,quantity,billing_model,charge_kind)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20)`, q.TenantID, uid, kid, request, q.GroupID, model, charge.Base, take, retail, debit, cost, margin, consumed, q.Version, string(snapshot), charge.Unit, charge.Spec, charge.Quantity, charge.Model, kind); err != nil {
		return 0, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE reseller_tenants SET distribution=distribution+$1 WHERE id=$2`, margin, q.TenantID)
	return remaining, err
}

func setPrices(ctx context.Context, tx *sql.Tx, tid, owner, actor int64, rates map[int64]decimal.Decimal, wholesale bool) error {
	if len(rates) == 0 {
		return invalid("请选择要修改的分组。")
	}
	ids := make([]int64, 0, len(rates))
	for id := range rates {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	notices := []string{}
	for _, id := range ids {
		rate := rates[id]
		if rate.Sign() <= 0 || !rate.Equal(rate.Round(4)) || rate.GreaterThanOrEqual(decimal.NewFromInt(1000000)) {
			return invalid("倍率须大于零，最多四位小数。")
		}
		var name string
		var take decimal.Decimal
		err := tx.QueryRowContext(ctx, `SELECT name,take FROM reseller_editable_rates WHERE tenant_id=$1 AND group_id=$2`, tid, id).Scan(&name, &take)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrPrice
		}
		if err != nil {
			return err
		}
		var advanced bool
		var old decimal.Decimal
		if err = tx.QueryRowContext(ctx, `SELECT retail,EXISTS(SELECT 1 FROM reseller_price_rules WHERE tenant_id=$1 AND group_id=$2) FROM reseller_editable_rates WHERE tenant_id=$1 AND group_id=$2`, tid, id).Scan(&old, &advanced); err != nil {
			return err
		}
		if advanced {
			return conflict("该组使用了分项规则，请在分组与定价页修改。")
		}
		op, err := randomHex(12)
		if err != nil {
			return err
		}
		if !wholesale {
			if rate.LessThan(take) {
				return conflict(fmt.Sprintf("%s 的零售倍率不能低于 %s×。", name, take))
			}
			if err = event(ctx, tx, actor, tid, id, "legacy_retail", "兼容倍率接口", op, old, rate); err != nil {
				return err
			}
			if _, err = tx.ExecContext(ctx, `INSERT INTO reseller_prices(tenant_id,group_id,retail) VALUES($1,$2,$3)
    ON CONFLICT(tenant_id,group_id) DO UPDATE SET retail=excluded.retail,updated_at=now()`, tid, id, rate); err != nil {
				return err
			}
			continue
		}
		if rate.Equal(take) {
			continue
		}
		if err = event(ctx, tx, actor, tid, id, "take", "分售专用拿货价", op, take, rate); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO reseller_group_grants(tenant_id,group_id,take) VALUES($1,$2,$3)
 ON CONFLICT(tenant_id,group_id) DO UPDATE SET take=excluded.take,legacy_owner_rate=false`, tid, id, rate); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO reseller_rate_changes(tenant_id,group_id,actor_id,old_rate,new_rate) VALUES($1,$2,$3,$4,$5)`, tid, id, actor, take, rate); err != nil {
			return err
		}
		notices = append(notices, fmt.Sprintf("%s：%s× → %s×", name, take.String(), rate.String()))
	}
	if len(notices) > 0 {
		_, err := tx.ExecContext(ctx, `INSERT INTO announcements(title,content,status,notify_mode,targeting,created_by,updated_by,created_at,updated_at)
    VALUES('代理拿货倍率已调整',$1,'active','popup',jsonb_build_object('recipient_id',$2::bigint),$3,$3,now(),now())`,
			strings.Join(notices, "\n")+"\n请检查零售倍率。低于拿货倍率的分组已暂停新调用。", owner, actor)
		return err
	}
	return nil
}
func (s *Store) SetPrices(ctx context.Context, tid, actor int64, rates map[int64]decimal.Decimal, wholesale bool) error {
	var uid int64
	err := transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := lockCatalog(ctx, tx); err != nil {
			return err
		}
		owner, state, err := lockTenant(ctx, tx, tid)
		if err != nil {
			return err
		}
		uid = owner
		if wholesale {
			var allowed bool
			if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id=$1 AND role='admin' AND tenant_id IS NULL AND status='active' AND deleted_at IS NULL)`, actor).Scan(&allowed); err != nil {
				return err
			}
			if !allowed {
				return ErrDenied
			}
		}
		if !wholesale && (owner != actor || state == "sealed") {
			return ErrDenied
		}
		return setPrices(ctx, tx, tid, owner, actor, rates, wholesale)
	})
	if err == nil && wholesale {
		s.clear(ctx, uid)
	}
	return err
}
func (s *Store) SetStatus(ctx context.Context, tid int64, status string) error {
	if status != "active" && status != "paused" && status != "sealed" {
		return invalid("状态无效。")
	}
	return transaction(ctx, s.DB, func(tx *sql.Tx) error {
		_, before, err := lockTenant(ctx, tx, tid)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE reseller_tenants SET status=$1 WHERE id=$2`, status, tid); err != nil {
			return err
		}
		if status == "sealed" {
			_, err = tx.ExecContext(ctx, `UPDATE redeem_codes SET status='disabled' WHERE tenant_id=$1 AND status='unused'`, tid)
			return err
		}
		if before == "sealed" {
			for _, face := range Faces {
				if err = restock(ctx, tx, tid, face); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (s *Store) Move(ctx context.Context, tid, uid int64, action, operation, method string, amount decimal.Decimal) error {
	method = strings.TrimSpace(method)
	if !operationID.MatchString(operation) || amount.Sign() <= 0 || !amount.Equal(amount.Round(8)) || (action != "transfer" && action != "withdraw") {
		return invalid("请填写有效的操作和金额。")
	}
	status := "completed"
	if action == "withdraw" {
		status = "pending"
		if method == "" || utf8.RuneCountInString(method) > 300 {
			return invalid("请填写收款方式，限 300 字。")
		}
	} else {
		method = ""
	}
	err := transaction(ctx, s.DB, func(tx *sql.Tx) error {
		owner, state, err := lockTenant(ctx, tx, tid)
		if err != nil {
			return err
		}
		if owner != uid || state == "sealed" {
			return ErrDenied
		}
		var same bool
		err = tx.QueryRowContext(ctx, `SELECT action=$3 AND amount=$4 AND method=$5 FROM reseller_funds WHERE tenant_id=$1 AND operation_id=$2`, tid, operation, action, amount, method).Scan(&same)
		if err == nil {
			if same {
				return nil
			}
			return conflict("该操作已经处理。")
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		res, err := tx.ExecContext(ctx, `UPDATE reseller_tenants SET distribution=distribution-$1 WHERE id=$2 AND distribution>100 AND distribution>=$1`, amount, tid)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return conflict("分销余额须大于 100，且金额不能超过可用分销余额。")
		}
		if action == "transfer" {
			res, err = tx.ExecContext(ctx, `UPDATE users SET balance=balance+$1,updated_at=now() WHERE id=$2 AND status='active' AND deleted_at IS NULL AND tenant_id IS NULL`, amount, uid)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n != 1 {
				return ErrDenied
			}
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO reseller_funds(tenant_id,action,amount,method,status,actor_id,operation_id) VALUES($1,$2,$3,$4,$5,$6,$7)`, tid, action, amount, method, status, uid, operation)
		return err
	})
	if err == nil && action == "transfer" {
		s.clear(ctx, uid)
	}
	return err
}
func (s *Store) ResolveWithdrawal(ctx context.Context, tid, id, actor int64, status, note string) error {
	if (status != "paid" && status != "rejected") || (status == "rejected" && strings.TrimSpace(note) == "") || utf8.RuneCountInString(note) > 300 {
		return invalid("请填写有效的处理结果。")
	}
	return transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if _, _, err := lockTenant(ctx, tx, tid); err != nil {
			return err
		}
		var amount decimal.Decimal
		err := tx.QueryRowContext(ctx, `UPDATE reseller_funds SET status=$1,handled_by=$2,handled_at=now(),remark=$3
    WHERE tenant_id=$4 AND id=$5 AND action='withdraw' AND status='pending' RETURNING amount`, status, actor, strings.TrimSpace(note), tid, id).Scan(&amount)
		if errors.Is(err, sql.ErrNoRows) {
			return conflict("工单已处理或不存在。")
		}
		if err != nil {
			return err
		}
		if status == "rejected" {
			_, err = tx.ExecContext(ctx, `UPDATE reseller_tenants SET distribution=distribution+$1 WHERE id=$2`, amount, tid)
		}
		return err
	})
}
