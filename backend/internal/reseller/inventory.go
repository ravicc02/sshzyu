package reseller

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
)

// A sold, unredeemed code is no longer available for sale. All inventory
// transitions take the tenant lock first so two redemptions cannot overfill it.
func issue(ctx context.Context, tx *sql.Tx, tid int64, face, count int) (string, error) {
	if !slices.Contains(Faces[:], face) || count < 1 || count > 100 {
		return "", invalid("面额仅支持 1、5、10、50、100，每次最多 100 张。")
	}
	batch, err := randomHex(8)
	if err != nil {
		return "", err
	}
	args := []any{tid, face, batch}
	values := make([]string, 0, count)
	for i := 0; i < count; i++ {
		suffix, err := randomHex(15)
		if err != nil {
			return "", err
		}
		args = append(args, "RS"+suffix)
		values = append(values, fmt.Sprintf("($1,$2,$3,$%d,'balance','unused',NULL,1,0)", len(args)))
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO redeem_codes(tenant_id,value,reseller_batch,code,type,status,expires_at,max_uses,used_count) VALUES `+strings.Join(values, ","), args...)
	return batch, err
}
func restock(ctx context.Context, tx *sql.Tx, tid int64, face int) error {
	var count int
	// Unsold inventory only: a sold, unredeemed code is no longer for sale.
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM redeem_codes WHERE tenant_id=$1 AND value=$2 AND status='unused' AND sold_at IS NULL`, tid, face).Scan(&count); err != nil {
		return err
	}
	if count >= LowStock {
		return nil
	}
	_, err := issue(ctx, tx, tid, face, StockTarget-count)
	return err
}
func (s *Store) Open(ctx context.Context, uid, actor int64, prices map[int64]decimal.Decimal) (int64, error) {
	return s.openApplication(ctx, uid, actor, prices, "", "", true)
}

// OpenAdmin opens a storefront for an admin. charge=false is a direct
// opening: no unlock fee and no minimum-balance requirement. charge=true
// keeps the standard fee and balance threshold.
func (s *Store) OpenAdmin(ctx context.Context, uid, actor int64, prices map[int64]decimal.Decimal, charge bool) (int64, error) {
	return s.openApplication(ctx, uid, actor, prices, "", "", charge)
}

// OpenApplication opens a storefront, recording the application name and
// reason in the tenant brand when the owner applies themselves.
func (s *Store) OpenApplication(ctx context.Context, uid, actor int64, prices map[int64]decimal.Decimal, name, reason string) (int64, error) {
	return s.openApplication(ctx, uid, actor, prices, name, reason, true)
}

func (s *Store) openApplication(ctx context.Context, uid, actor int64, prices map[int64]decimal.Decimal, name, reason string, charge bool) (int64, error) {
	name = strings.TrimSpace(name)
	reason = strings.TrimSpace(reason)
	if (name == "") != (reason == "") {
		return 0, invalid("请填写分站名称和申请理由。")
	}
	if len([]rune(name)) > 120 || len([]rune(reason)) > 1000 {
		return 0, invalid("分站名称最多 120 字，申请理由最多 1000 字。")
	}
	var tid int64
	err := transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if err := lockCatalog(ctx, tx); err != nil {
			return err
		}
		var balance decimal.Decimal
		err := tx.QueryRowContext(ctx, `SELECT balance FROM users WHERE id=$1 AND tenant_id IS NULL AND status='active' AND deleted_at IS NULL FOR UPDATE`, uid).Scan(&balance)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrDenied
		}
		if err != nil {
			return err
		}
		// A retried opening always returns the original tenant without a second fee.
		if err = tx.QueryRowContext(ctx, `SELECT id FROM reseller_tenants WHERE owner_id=$1`, uid).Scan(&tid); err == nil {
			return nil
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		fee := 0
		if charge {
			if balance.LessThan(decimal.NewFromInt(OpenAt)) {
				return conflict("主余额至少需要 100，开通扣除 50 后须保留 50。")
			}
			fee = Fee
			if _, err = tx.ExecContext(ctx, `UPDATE users SET balance=balance-50,updated_at=now() WHERE id=$1`, uid); err != nil {
				return err
			}
		}
		brand, err := json.Marshal(Brand{Name: name, ApplicationReason: reason})
		if err != nil {
			return err
		}
		if err = tx.QueryRowContext(ctx, `INSERT INTO reseller_tenants(owner_id,opened_by,brand) VALUES($1,$2,$3) RETURNING id`, uid, actor, string(brand)).Scan(&tid); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO reseller_funds(tenant_id,action,amount,status,actor_id,operation_id) VALUES($1,'open',$3,'completed',$2,'open')`, tid, actor, fee); err != nil {
			return err
		}
		// New storefronts never inherit historical listing consent. Restricted
		// accounts start on the precise explicitly allowed public set.
		if _, err = tx.ExecContext(ctx, `UPDATE reseller_tenants SET allocation_mode='selected' WHERE id=$1 AND EXISTS(SELECT 1 FROM users WHERE id=$2 AND restrict_public_groups)`, tid, uid); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO reseller_group_grants(tenant_id,group_id,selected)
   SELECT $1,g.id,true FROM users u JOIN user_allowed_groups a ON a.user_id=u.id JOIN groups g ON g.id=a.group_id
   LEFT JOIN reseller_catalog_groups d ON d.group_id=g.id WHERE u.id=$2 AND u.restrict_public_groups AND NOT g.is_exclusive
   AND g.status='active' AND g.deleted_at IS NULL AND g.subscription_type='standard' AND coalesce(d.scope,'all')='all'`, tid, uid); err != nil {
			return err
		}
		if len(prices) > 0 {
			if err = setPrices(ctx, tx, tid, uid, actor, prices, false); err != nil {
				return err
			}
		}
		for _, face := range Faces {
			if _, err = issue(ctx, tx, tid, face, StockTarget); err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil {
		s.clear(ctx, uid)
	}
	return tid, err
}
func (s *Store) Issue(ctx context.Context, tid int64, face, count int) (string, error) {
	var batch string
	err := transaction(ctx, s.DB, func(tx *sql.Tx) error {
		_, status, err := lockTenant(ctx, tx, tid)
		if err != nil {
			return err
		}
		if status == "sealed" {
			return ErrDenied
		}
		batch, err = issue(ctx, tx, tid, face, count)
		return err
	})
	return batch, err
}
func (s *Store) MarkCodes(ctx context.Context, tid int64, id int64, batch string, sold bool) error {
	if (id <= 0) == (batch == "") || sold && batch != "" {
		return invalid("请选择单张兑换码或一个批次。")
	}
	return transaction(ctx, s.DB, func(tx *sql.Tx) error {
		_, status, err := lockTenant(ctx, tx, tid)
		if err != nil {
			return err
		}
		if status == "sealed" {
			return ErrDenied
		}
		changes := `status='disabled'`
		if sold {
			changes = `sold_at=now()`
		}
		rows, err := tx.QueryContext(ctx, `UPDATE redeem_codes SET `+changes+` WHERE tenant_id=$1 AND status='unused' AND (($2::bigint>0 AND id=$2) OR ($3::text<>'' AND reseller_batch=$3)) AND (NOT $4 OR sold_at IS NULL) RETURNING value::int`, tid, id, batch, sold)
		if err != nil {
			return err
		}
		faces := map[int]bool{}
		for rows.Next() {
			var face int
			if err = rows.Scan(&face); err != nil {
				rows.Close()
				return err
			}
			faces[face] = true
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			return err
		}
		if len(faces) == 0 {
			return conflict("所选兑换码已处理，请刷新库存。")
		}
		for face := range faces {
			if err = restock(ctx, tx, tid, face); err != nil {
				return err
			}
		}
		return nil
	})
}

// Rate limit all attempts, reserve failure slots atomically before looking up a
// code, and refund the slot only on confirmed success. Redis errors fail closed.
var attemptScript = redis.NewScript(`
local function increment(key, seconds)
 local n = redis.call('INCR',key)
 if n == 1 then redis.call('EXPIRE',key,seconds) end
 return n
end
if increment(KEYS[1],60)>30 or increment(KEYS[2],60)>10 then return 0 end
if increment(KEYS[3],900)>5 then return 0 end
return 1`)
var successScript = redis.NewScript(`if redis.call('EXISTS',KEYS[1]) == 1 and tonumber(redis.call('GET',KEYS[1]))>0 then redis.call('DECR',KEYS[1]) end return 1`)

func (s *Store) ReserveAttempt(ctx context.Context, uid int64, ip string) (func(), error) {
	if s.Redis == nil {
		return nil, ErrLocked
	}
	prefix := fmt.Sprintf("reseller:redeem:%d:", ID(ctx))
	user := fmt.Sprint(uid)
	keys := []string{prefix + "ip:" + ip, prefix + "user:" + user, prefix + "fail:" + user}
	allowed, err := attemptScript.Run(ctx, s.Redis, keys).Int()
	if err != nil || allowed != 1 {
		return nil, ErrLocked
	}
	return func() {
		c, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		_ = successScript.Run(c, s.Redis, keys[2:]).Err()
	}, nil
}

type Redemption struct {
	ID      int64           `json:"id"`
	Type    string          `json:"type"`
	Value   decimal.Decimal `json:"-"`
	Balance decimal.Decimal `json:"-"`
}

func (s *Store) Redeem(ctx context.Context, tid, uid int64, code string) (Redemption, error) {
	result := Redemption{Type: "balance"}
	code = strings.ToUpper(strings.TrimSpace(code))
	rejected := invalid("兑换码无效或已使用。")
	if tid <= 0 || tid != ID(ctx) || len(code) != 32 || !strings.HasPrefix(code, "RS") {
		return result, rejected
	}
	err := transaction(ctx, s.DB, func(tx *sql.Tx) error {
		_, status, err := lockTenant(ctx, tx, tid)
		if err != nil {
			return err
		}
		if status == "sealed" {
			return ErrUnavailable
		}
		var email string
		err = tx.QueryRowContext(ctx, `SELECT email FROM users WHERE id=$1 AND tenant_id=$2 AND status='active' AND deleted_at IS NULL FOR UPDATE`, uid, tid).Scan(&email)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrDenied
		}
		if err != nil {
			return err
		}
		err = tx.QueryRowContext(ctx, `UPDATE redeem_codes SET status='used',used_by=$1,used_at=now(),used_count=1
     WHERE tenant_id=$2 AND code=$3 AND status='unused' AND used_by IS NULL AND used_count=0 AND expires_at IS NULL RETURNING id,value`, uid, tid, code).Scan(&result.ID, &result.Value)
		if errors.Is(err, sql.ErrNoRows) {
			return rejected
		}
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO redeem_code_claims(redeem_code_id,user_id,email,type,value) VALUES($1,$2,$3,'balance',$4)`, result.ID, uid, email, result.Value); err != nil {
			return err
		}
		if err = tx.QueryRowContext(ctx, `UPDATE users SET balance=balance+$1,total_recharged=total_recharged+$1,updated_at=now() WHERE id=$2 AND tenant_id=$3 RETURNING balance`, result.Value, uid, tid).Scan(&result.Balance); err != nil {
			return err
		}
		return restock(ctx, tx, tid, int(result.Value.IntPart()))
	})
	if err == nil {
		s.clear(ctx, uid)
	}
	return result, err
}
