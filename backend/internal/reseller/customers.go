package reseller

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/shopspring/decimal"
	"golang.org/x/crypto/bcrypt"
)

// Customer management for one tenant. Every method takes a tenant ID that the
// caller derived from the authenticated owner (or, on the admin console, from
// the admin route) and binds every read and write to it: a customer ID from
// another tenant is indistinguishable from a missing record. Client input
// never supplies the tenant identity on the owner routes.
//
// Balance model: a grant moves money owner main wallet -> customer and is
// tracked as reseller_grant_outstanding on the customer. Usage settlement
// consumes that outstanding amount instead of debiting the owner's main
// wallet again, so a granted balance is paid for exactly once, at grant time.
// A clawback moves customer -> owner main wallet and is capped at the
// outstanding grant, so balance that arrived through redeem codes (which the
// owner sells offline and is charged for at usage time) can never be turned
// into main-wallet balance. Neither direction creates distribution balance;
// distribution still comes only from settled usage margin.

const (
	maxTransferAmount = 1000000
	maxLimitValue     = 1000000
	maxNotesRunes     = 2000
	maxRemarkRunes    = 300
)

func validTransferAmount(amount decimal.Decimal) bool {
	return amount.Sign() > 0 && amount.Equal(amount.Round(8)) &&
		amount.LessThanOrEqual(decimal.NewFromInt(maxTransferAmount))
}

// grantConsumed is the part of a settlement debit already funded by a grant.
func grantConsumed(debit, outstanding decimal.Decimal) decimal.Decimal {
	if outstanding.Sign() <= 0 {
		return decimal.Zero
	}
	if outstanding.LessThan(debit) {
		return outstanding
	}
	return debit
}

func recordEvent(ctx context.Context, tx *sql.Tx, tid, cid, actor int64, action string, details map[string]any) error {
	raw, err := json.Marshal(details)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO reseller_customer_events(tenant_id,customer_id,actor_id,action,details)
	 VALUES($1,$2,$3,$4,$5)`, tid, cid, actor, action, string(raw))
	return err
}

// lockCustomer verifies the customer belongs to the tenant and locks the row.
// Callers hold the tenant lock first, so lock order is always
// tenant -> owner -> customer, matching settlement.
func lockCustomer(ctx context.Context, tx *sql.Tx, tid, cid int64) error {
	var id int64
	err := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE id=$1 AND tenant_id=$2 AND deleted_at IS NULL FOR UPDATE`, cid, tid).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrMissing
	}
	return err
}

type TransferResult struct {
	ID               int64           `json:"id"`
	Direction        string          `json:"direction"`
	Amount           decimal.Decimal `json:"amount"`
	OwnerBalance     decimal.Decimal `json:"ownerBalance"`
	CustomerBalance  decimal.Decimal `json:"customerBalance"`
	GrantOutstanding decimal.Decimal `json:"grantOutstanding"`
	Replayed         bool            `json:"replayed"`
}

// CustomerBalance grants (owner main -> customer) or claws back
// (customer -> owner main) balance, idempotently by operation ID.
func (s *Store) CustomerBalance(ctx context.Context, tid, cid, actor int64, direction, operation, remark string, amount decimal.Decimal) (TransferResult, error) {
	remark = strings.TrimSpace(remark)
	if (direction != "grant" && direction != "clawback") || !operationID.MatchString(operation) ||
		!validTransferAmount(amount) || utf8.RuneCountInString(remark) > maxRemarkRunes {
		return TransferResult{}, invalid("请填写有效的划转方向、金额和操作编号。")
	}
	var result TransferResult
	var owner int64
	err := transaction(ctx, s.DB, func(tx *sql.Tx) error {
		ownerID, state, err := lockTenant(ctx, tx, tid)
		if err != nil {
			return err
		}
		owner = ownerID
		if state == "sealed" {
			return ErrDenied
		}
		// Idempotent replay: the same operation with the same parameters
		// returns the recorded outcome without moving money again.
		var prev TransferResult
		var prevCustomer int64
		var prevRemark string
		err = tx.QueryRowContext(ctx, `SELECT id,customer_id,direction,amount,remark,owner_balance_after,customer_balance_after,grant_outstanding_after
		 FROM reseller_customer_transfers WHERE tenant_id=$1 AND operation_id=$2`, tid, operation).
			Scan(&prev.ID, &prevCustomer, &prev.Direction, &prev.Amount, &prevRemark, &prev.OwnerBalance, &prev.CustomerBalance, &prev.GrantOutstanding)
		if err == nil {
			if prevCustomer != cid || prev.Direction != direction || !prev.Amount.Equal(amount) || prevRemark != remark {
				return conflict("该操作已经处理。")
			}
			prev.Replayed = true
			result = prev
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err = lockCustomer(ctx, tx, tid, cid); err != nil {
			return err
		}
		var ownerBalance, customerBalance, outstanding decimal.Decimal
		if err = tx.QueryRowContext(ctx, `SELECT balance FROM users WHERE id=$1 AND tenant_id IS NULL AND deleted_at IS NULL FOR UPDATE`, owner).Scan(&ownerBalance); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrDenied
			}
			return err
		}
		if err = tx.QueryRowContext(ctx, `SELECT balance,reseller_grant_outstanding FROM users WHERE id=$1`, cid).Scan(&customerBalance, &outstanding); err != nil {
			return err
		}
		switch direction {
		case "grant":
			// The 50 minimum stays in the main wallet so a grant cannot
			// pause the storefront by itself.
			if ownerBalance.LessThan(decimal.NewFromInt(Minimum).Add(amount)) {
				return conflict("主余额不足：划转后须保留最低预存 50。")
			}
			ownerBalance = ownerBalance.Sub(amount)
			customerBalance = customerBalance.Add(amount)
			outstanding = outstanding.Add(amount)
		case "clawback":
			if amount.GreaterThan(customerBalance) {
				return conflict("客户余额不足。")
			}
			if amount.GreaterThan(outstanding) {
				return conflict("划回金额不能超过尚未消耗的划入余额，兑换码充值的余额不能划回主余额。")
			}
			ownerBalance = ownerBalance.Add(amount)
			customerBalance = customerBalance.Sub(amount)
			outstanding = outstanding.Sub(amount)
		}
		if _, err = tx.ExecContext(ctx, `UPDATE users SET balance=$1,updated_at=now() WHERE id=$2`, ownerBalance, owner); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE users SET balance=$1,reseller_grant_outstanding=$2,updated_at=now() WHERE id=$3 AND tenant_id=$4`,
			customerBalance, outstanding, cid, tid); err != nil {
			return err
		}
		err = tx.QueryRowContext(ctx, `INSERT INTO reseller_customer_transfers
		 (tenant_id,customer_id,actor_id,direction,amount,remark,operation_id,owner_balance_after,customer_balance_after,grant_outstanding_after)
		 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`,
			tid, cid, actor, direction, amount, remark, operation, ownerBalance, customerBalance, outstanding).Scan(&result.ID)
		if err != nil {
			return err
		}
		result = TransferResult{ID: result.ID, Direction: direction, Amount: amount,
			OwnerBalance: ownerBalance, CustomerBalance: customerBalance, GrantOutstanding: outstanding}
		return recordEvent(ctx, tx, tid, cid, actor, "balance."+direction,
			map[string]any{"amount": amount.String(), "remark": remark, "transferId": result.ID})
	})
	if err == nil && !result.Replayed {
		s.clear(ctx, owner)
		s.clear(ctx, cid)
	}
	return result, err
}

// SetCustomerStatus enables or disables a tenant customer account.
func (s *Store) SetCustomerStatus(ctx context.Context, tid, cid, actor int64, status string) error {
	if status != "active" && status != "disabled" {
		return invalid("状态无效。")
	}
	err := transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if _, _, err := lockTenant(ctx, tx, tid); err != nil {
			return err
		}
		if err := lockCustomer(ctx, tx, tid, cid); err != nil {
			return err
		}
		var before string
		if err := tx.QueryRowContext(ctx, `SELECT status FROM users WHERE id=$1`, cid).Scan(&before); err != nil {
			return err
		}
		if before == status {
			return nil
		}
		if _, err := tx.ExecContext(ctx, `UPDATE users SET status=$1,updated_at=now() WHERE id=$2 AND tenant_id=$3`, status, cid, tid); err != nil {
			return err
		}
		return recordEvent(ctx, tx, tid, cid, actor, "status", map[string]any{"before": before, "after": status})
	})
	if err == nil {
		s.clear(ctx, cid)
	}
	return err
}

const passwordAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789"

func generatePassword() (string, error) {
	raw := make([]byte, 18)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	var b strings.Builder
	for _, c := range raw {
		b.WriteByte(passwordAlphabet[int(c)%len(passwordAlphabet)])
	}
	return b.String(), nil
}

func validPassword(password string) bool {
	// Same floor as registration; bcrypt only reads the first 72 bytes.
	return len(password) >= 6 && len(password) <= 72
}

// ResetCustomerPassword sets a new password, generating one when password is
// empty. A generated password is returned exactly once, in this response.
// Changing the hash invalidates existing access tokens (their version is a
// fingerprint of the hash); refresh sessions are revoked best-effort.
func (s *Store) ResetCustomerPassword(ctx context.Context, tid, cid, actor int64, password string) (string, error) {
	generated := ""
	if password == "" {
		var err error
		if generated, err = generatePassword(); err != nil {
			return "", err
		}
		password = generated
	}
	if !validPassword(password) {
		return "", invalid("密码至少 6 位，最多 72 字节。")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	err = transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if _, _, err := lockTenant(ctx, tx, tid); err != nil {
			return err
		}
		if err := lockCustomer(ctx, tx, tid, cid); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE users SET password_hash=$1,updated_at=now() WHERE id=$2 AND tenant_id=$3`,
			string(hash), cid, tid); err != nil {
			return err
		}
		return recordEvent(ctx, tx, tid, cid, actor, "password.reset", map[string]any{"generated": generated != ""})
	})
	if err != nil {
		return "", err
	}
	s.revokeRefreshSessions(ctx, cid)
	s.clear(ctx, cid)
	return generated, nil
}

// revokeRefreshSessions mirrors repository.DeleteUserRefreshTokens key layout.
// Best-effort: the password-hash fingerprint already rejects old tokens.
func (s *Store) revokeRefreshSessions(ctx context.Context, uid int64) {
	if s.Redis == nil {
		return
	}
	setKey := fmt.Sprintf("user_refresh_tokens:%d", uid)
	hashes, err := s.Redis.SMembers(ctx, setKey).Result()
	if err != nil {
		return
	}
	keys := make([]string, 0, len(hashes)+1)
	for _, hash := range hashes {
		keys = append(keys, "refresh_token:"+hash)
	}
	keys = append(keys, setKey)
	_ = s.Redis.Del(ctx, keys...).Err()
}

// SetCustomerLimits updates user-level concurrency and/or RPM limit.
// A nil pointer leaves the field unchanged; 0 means unlimited.
func (s *Store) SetCustomerLimits(ctx context.Context, tid, cid, actor int64, concurrency, rpmLimit *int) error {
	if concurrency == nil && rpmLimit == nil {
		return invalid("请填写并发或 RPM 上限。")
	}
	for _, v := range []*int{concurrency, rpmLimit} {
		if v != nil && (*v < 0 || *v > maxLimitValue) {
			return invalid("并发与 RPM 上限须在 0 到 1000000 之间，0 表示不限。")
		}
	}
	err := transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if _, _, err := lockTenant(ctx, tx, tid); err != nil {
			return err
		}
		if err := lockCustomer(ctx, tx, tid, cid); err != nil {
			return err
		}
		var beforeConcurrency, beforeRPM int
		if err := tx.QueryRowContext(ctx, `SELECT concurrency,rpm_limit FROM users WHERE id=$1`, cid).Scan(&beforeConcurrency, &beforeRPM); err != nil {
			return err
		}
		afterConcurrency, afterRPM := beforeConcurrency, beforeRPM
		if concurrency != nil {
			afterConcurrency = *concurrency
		}
		if rpmLimit != nil {
			afterRPM = *rpmLimit
		}
		if _, err := tx.ExecContext(ctx, `UPDATE users SET concurrency=$1,rpm_limit=$2,updated_at=now() WHERE id=$3 AND tenant_id=$4`,
			afterConcurrency, afterRPM, cid, tid); err != nil {
			return err
		}
		return recordEvent(ctx, tx, tid, cid, actor, "limits", map[string]any{
			"concurrencyBefore": beforeConcurrency, "concurrencyAfter": afterConcurrency,
			"rpmBefore": beforeRPM, "rpmAfter": afterRPM})
	})
	if err == nil {
		s.clear(ctx, cid)
	}
	return err
}

// SetCustomerNotes replaces the reseller-visible remark on a customer.
func (s *Store) SetCustomerNotes(ctx context.Context, tid, cid, actor int64, notes string) error {
	if utf8.RuneCountInString(notes) > maxNotesRunes {
		return invalid("备注最多 2000 字。")
	}
	return transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if _, _, err := lockTenant(ctx, tx, tid); err != nil {
			return err
		}
		if err := lockCustomer(ctx, tx, tid, cid); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE users SET notes=$1,updated_at=now() WHERE id=$2 AND tenant_id=$3`, notes, cid, tid); err != nil {
			return err
		}
		return recordEvent(ctx, tx, tid, cid, actor, "notes", map[string]any{"notes": notes})
	})
}

func validCustomerRate(rate, take decimal.Decimal) bool {
	return rate.Sign() > 0 && rate.Equal(rate.Round(4)) &&
		rate.LessThan(decimal.NewFromInt(1000000)) && !rate.LessThan(take)
}

// SetCustomerGroupRates sets or clears (nil value) per-customer group rate
// multipliers. A customer rate is the absolute effective multiplier for that
// customer and group: Quote uses it in place of the tenant retail rate, so
// debit = official * customerRate, margin = debit - official * take. It must
// not be below the current take rate; if the take rate later rises above it,
// that customer/group pauses with ErrPrice exactly like retail < take.
func (s *Store) SetCustomerGroupRates(ctx context.Context, tid, cid, actor int64, rates map[int64]*decimal.Decimal) error {
	if len(rates) == 0 {
		return invalid("请选择要修改的分组。")
	}
	ids := make([]int64, 0, len(rates))
	for id := range rates {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	err := transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if _, _, err := lockTenant(ctx, tx, tid); err != nil {
			return err
		}
		if err := lockCustomer(ctx, tx, tid, cid); err != nil {
			return err
		}
		changes := map[string]any{}
		for _, gid := range ids {
			var name string
			var take decimal.Decimal
			err := tx.QueryRowContext(ctx, `SELECT name,take FROM reseller_editable_rates WHERE tenant_id=$1 AND group_id=$2 AND (listed OR $3)`, tid, gid, rates[gid] == nil).Scan(&name, &take)
			if errors.Is(err, sql.ErrNoRows) {
				return ErrPrice
			}
			if err != nil {
				return err
			}
			rate := rates[gid]
			if rate == nil {
				// Preserve a per-group RPM override sharing the row.
				if _, err = tx.ExecContext(ctx, `UPDATE user_group_rate_multipliers SET rate_multiplier=NULL,updated_at=now()
				 WHERE user_id=$1 AND group_id=$2 AND rpm_override IS NOT NULL`, cid, gid); err != nil {
					return err
				}
				if _, err = tx.ExecContext(ctx, `DELETE FROM user_group_rate_multipliers
				 WHERE user_id=$1 AND group_id=$2 AND rpm_override IS NULL`, cid, gid); err != nil {
					return err
				}
				changes[fmt.Sprint(gid)] = nil
				continue
			}
			if !validCustomerRate(*rate, take) {
				return conflict(fmt.Sprintf("%s 的客户倍率不能低于拿货倍率 %s×，且最多四位小数。", name, take))
			}
			if _, err = tx.ExecContext(ctx, `INSERT INTO user_group_rate_multipliers(user_id,group_id,rate_multiplier,created_at,updated_at)
			 VALUES($1,$2,$3,now(),now()) ON CONFLICT(user_id,group_id) DO UPDATE SET rate_multiplier=excluded.rate_multiplier,updated_at=now()`,
				cid, gid, *rate); err != nil {
				return err
			}
			changes[fmt.Sprint(gid)] = rate.String()
		}
		return recordEvent(ctx, tx, tid, cid, actor, "group_rates", map[string]any{"rates": changes})
	})
	if err == nil {
		s.clear(ctx, cid)
	}
	return err
}

// SetCustomerKeyStatus disables a customer's API key, or re-enables a disabled
// one. Re-enabling recomputes quota/expired state instead of forcing active.
// The key must belong to this customer of this tenant; key material is never
// returned to the reseller.
func (s *Store) SetCustomerKeyStatus(ctx context.Context, tid, cid, actor, keyID int64, status string) error {
	if status != "active" && status != "disabled" {
		return invalid("状态无效。")
	}
	err := transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if _, _, err := lockTenant(ctx, tx, tid); err != nil {
			return err
		}
		if err := lockCustomer(ctx, tx, tid, cid); err != nil {
			return err
		}
		var before string
		err := tx.QueryRowContext(ctx, `SELECT status FROM api_keys
		 WHERE id=$1 AND user_id=$2 AND tenant_id=$3 AND deleted_at IS NULL FOR UPDATE`, keyID, cid, tid).Scan(&before)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrMissing
		}
		if err != nil {
			return err
		}
		var after string
		if status == "disabled" {
			after = "disabled"
		} else {
			if before != "disabled" {
				return conflict("只有已停用的密钥可以启用。")
			}
			err = tx.QueryRowContext(ctx, `SELECT CASE
			 WHEN expires_at IS NOT NULL AND expires_at<=now() THEN 'expired'
			 WHEN quota>0 AND quota_used>=quota THEN 'quota_exhausted'
			 ELSE 'active' END FROM api_keys WHERE id=$1`, keyID).Scan(&after)
			if err != nil {
				return err
			}
		}
		if before != after {
			if _, err = tx.ExecContext(ctx, `UPDATE api_keys SET status=$1,updated_at=now()
			 WHERE id=$2 AND user_id=$3 AND tenant_id=$4`, after, keyID, cid, tid); err != nil {
				return err
			}
		}
		return recordEvent(ctx, tx, tid, cid, actor, "key.status",
			map[string]any{"keyId": keyID, "before": before, "after": after})
	})
	if err == nil {
		s.clear(ctx, cid)
	}
	return err
}
