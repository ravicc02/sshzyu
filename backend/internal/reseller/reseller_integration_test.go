//go:build integration

package reseller_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/reseller"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

// Use a fresh, isolated database. No test writes to a shared live schema.
func TestResellerPostgres(t *testing.T) {
	dsn := os.Getenv("RESELLER_TEST_DSN")
	if dsn == "" {
		t.Skip("set RESELLER_TEST_DSN for an empty reseller_acceptance database")
	}
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer db.Close()
	ctx := context.Background()
	var name string
	var fresh bool
	require.NoError(t, db.QueryRow(`SELECT current_database(),to_regclass('public.users') IS NULL`).Scan(&name, &fresh))
	require.Equal(t, "reseller_acceptance", name)
	require.True(t, fresh)
	require.NoError(t, repository.ApplyMigrations(ctx, db))
	require.NoError(t, repository.ApplyMigrations(ctx, db))
	migration, err := migrations.FS.ReadFile("276_reseller_tenants.sql")
	require.NoError(t, err)
	_, err = db.Exec(string(migration))
	require.NoError(t, err)
	cache := redis.NewClient(&redis.Options{Addr: os.Getenv("RESELLER_TEST_REDIS"), Password: os.Getenv("RESELLER_TEST_REDIS_PASSWORD")})
	defer cache.Close()
	require.NoError(t, cache.Ping(ctx).Err())
	store := reseller.New(db, cache)
	exec := func(query string, args ...any) { t.Helper(); _, e := db.Exec(query, args...); require.NoError(t, e) }
	id := func(query string, args ...any) int64 {
		t.Helper()
		var v int64
		require.NoError(t, db.QueryRow(query, args...).Scan(&v))
		return v
	}
	money := func(query, expected string, args ...any) {
		t.Helper()
		var v decimal.Decimal
		require.NoError(t, db.QueryRow(query, args...).Scan(&v))
		require.True(t, v.Equal(decimal.RequireFromString(expected)), "got %s, want %s", v, expected)
	}
	user := func(b int, tid any) int64 {
		return id(`INSERT INTO users(email,password_hash,balance,tenant_id) VALUES($1,'unused',$2,$3) RETURNING id`, uuid.NewString()+"@example.org", b, tid)
	}
	owner := user(200, nil)
	second := user(100, nil)
	low := user(99, nil)
	gid := id(`INSERT INTO groups(name,rate_multiplier,platform,subscription_type) VALUES('Group A',1,'openai','standard') RETURNING id`)
	var tid, other int64
	t.Run("opening_threshold_once_and_initial_stock", func(t *testing.T) {
		_, err := store.Open(ctx, low, low, nil)
		require.Error(t, err)
		money("SELECT balance FROM users WHERE id=$1", "99", low)
		tid, err = store.Open(ctx, owner, owner, nil)
		require.NoError(t, err)
		retry, err := store.Open(ctx, owner, owner, nil)
		require.NoError(t, err)
		require.Equal(t, tid, retry)
		money("SELECT balance FROM users WHERE id=$1", "150", owner)
		other, err = store.Open(ctx, second, second, nil)
		require.NoError(t, err)
		money("SELECT balance FROM users WHERE id=$1", "50", second)
		require.EqualValues(t, 500, id("SELECT count(*) FROM redeem_codes WHERE tenant_id=$1 AND expires_at IS NULL", tid))
		money("SELECT sum(value) FROM redeem_codes WHERE tenant_id=$1", "16600", tid)
		for _, face := range reseller.Faces {
			require.EqualValues(t, 100, id("SELECT count(*) FROM redeem_codes WHERE tenant_id=$1 AND value=$2", tid, face))
		}
		require.EqualValues(t, 1, id("SELECT count(*) FROM reseller_funds WHERE tenant_id=$1 AND action='open'", tid))
	})
	if tid == 0 || other == 0 {
		t.FailNow()
	}
	scoped := func(id int64) context.Context {
		return reseller.WithScope(ctx, reseller.Scope{Store: store, Site: reseller.Site{Mode: "tenant", ID: id}})
	}
	c1 := user(0, tid)
	c2 := user(0, other)
	kid := id(`INSERT INTO api_keys(user_id,key,name,group_id) VALUES($1,$2,'key',$3) RETURNING id`, c1, uuid.NewString(), gid)
	require.Equal(t, tid, id("SELECT tenant_id FROM api_keys WHERE id=$1", kid))
	t.Run("redeem_isolation_prepaid_and_single_claim", func(t *testing.T) {
		var code string
		require.NoError(t, db.QueryRow("SELECT code FROM redeem_codes WHERE tenant_id=$1 AND value=100 LIMIT 1", tid).Scan(&code))
		_, err := store.Redeem(scoped(other), other, c2, code)
		require.Error(t, err)
		_, err = store.Redeem(ctx, 0, owner, code)
		require.Error(t, err)
		_, err = store.Redeem(scoped(tid), tid, c2, code)
		require.Error(t, err)
		var success atomic.Int32
		var wg sync.WaitGroup
		for range 8 {
			wg.Go(func() {
				if _, e := store.Redeem(scoped(tid), tid, c1, code); e == nil {
					success.Add(1)
				}
			})
		}
		wg.Wait()
		require.EqualValues(t, 1, success.Load())
		money("SELECT balance FROM users WHERE id=$1", "100", c1)
		money("SELECT distribution FROM reseller_tenants WHERE id=$1", "0", tid)
		_, err = store.Customer(ctx, tid, c2)
		require.ErrorIs(t, err, reseller.ErrMissing)
	})
	t.Run("restock_only_below_twenty", func(t *testing.T) {
		stock := func() int64 {
			return id("SELECT count(*) FROM redeem_codes WHERE tenant_id=$1 AND value=5 AND status='unused' AND sold_at IS NULL", tid)
		}
		for range 80 {
			codeID := id("SELECT id FROM redeem_codes WHERE tenant_id=$1 AND value=5 AND sold_at IS NULL LIMIT 1", tid)
			require.NoError(t, store.MarkCodes(ctx, tid, codeID, "", true))
		}
		require.EqualValues(t, 20, stock())
		codeID := id("SELECT id FROM redeem_codes WHERE tenant_id=$1 AND value=5 AND sold_at IS NULL LIMIT 1", tid)
		require.NoError(t, store.MarkCodes(ctx, tid, codeID, "", true))
		require.EqualValues(t, 100, stock())
		money("SELECT balance FROM users WHERE id=$1", "150", owner)
	})
	t.Run("failed_redemptions_lock_per_account", func(t *testing.T) {
		for range 5 {
			_, err := store.ReserveAttempt(scoped(tid), c1, "127.0.0.1")
			require.NoError(t, err)
		}
		_, err := store.ReserveAttempt(scoped(tid), c1, "127.0.0.1")
		require.ErrorIs(t, err, reseller.ErrLocked)
		ok, err := store.ReserveAttempt(scoped(other), c2, "127.0.0.1")
		require.NoError(t, err)
		ok()
	})
	rates := func(v string) map[int64]decimal.Decimal {
		return map[int64]decimal.Decimal{gid: decimal.RequireFromString(v)}
	}
	t.Run("default_follow_account_announcement_floor_and_pause", func(t *testing.T) {
		q, e := store.Quote(ctx, tid, c1, kid, gid)
		require.NoError(t, e)
		require.True(t, q.Take.Equal(q.Retail))
		require.Error(t, store.SetPrices(ctx, tid, owner, rates("0.9"), false))
		require.NoError(t, store.SetPrices(ctx, tid, owner, rates("1.5"), false))
		require.NoError(t, store.SetPrices(ctx, tid, second, rates("2"), true))
		money("SELECT rate_multiplier FROM user_group_rate_multipliers WHERE user_id=$1 AND group_id=$2", "2", owner, gid)
		require.EqualValues(t, 1, id("SELECT count(*) FROM announcements WHERE (targeting->>'recipient_id')::bigint=$1", owner))
		_, e = store.Quote(ctx, tid, c1, kid, gid)
		require.ErrorIs(t, e, reseller.ErrPrice)
		require.NoError(t, store.SetPrices(ctx, tid, second, rates("1"), true))
		exec("UPDATE users SET balance=49.99 WHERE id=$1", owner)
		_, e = store.Quote(ctx, tid, c1, kid, gid)
		require.ErrorIs(t, e, reseller.ErrUnavailable)
		exec("UPDATE users SET balance=50 WHERE id=$1", owner)
		_, e = store.Quote(ctx, tid, c1, kid, gid)
		require.NoError(t, e)
		exec("UPDATE users SET balance=150 WHERE id=$1", owner)
	})
	repo := repository.NewUsageBillingRepository(nil, db)
	quote, e := store.Quote(ctx, tid, c1, kid, gid)
	require.NoError(t, e)
	command := func(req string, amount float64) *service.UsageBillingCommand {
		return &service.UsageBillingCommand{ResellerQuote: quote, OfficialCost: amount, UserID: c1, APIKeyID: kid, RequestID: req, Model: "model", BalanceCost: amount * 1.5}
	}
	t.Run("concurrent_request_dedup_and_reconciliation", func(t *testing.T) {
		var wg sync.WaitGroup
		var applied, fail atomic.Int32
		for range 12 {
			wg.Go(func() {
				res, err := repo.Apply(ctx, command("one", 2))
				if err != nil {
					fail.Add(1)
				} else if res.Applied {
					applied.Add(1)
				}
			})
		}
		wg.Wait()
		require.EqualValues(t, 0, fail.Load())
		require.EqualValues(t, 1, applied.Load())
		money("SELECT balance FROM users WHERE id=$1", "147", owner)
		money("SELECT balance FROM users WHERE id=$1", "97", c1)
		money("SELECT distribution FROM reseller_tenants WHERE id=$1", "1", tid)
		require.EqualValues(t, 1, id("SELECT count(*) FROM reseller_settlements WHERE tenant_id=$1", tid))
		_, e := repo.Apply(ctx, command("one", 1))
		require.ErrorIs(t, e, service.ErrUsageBillingRequestConflict)
		_, e = repo.ApplyBatch(ctx, []*service.UsageBillingCommand{command("no-bypass", 2)})
		require.Error(t, e)
	})
	t.Run("concurrent_balance_guard_and_rollback", func(t *testing.T) {
		exec("UPDATE users SET balance=51 WHERE id=$1", owner)
		var wg sync.WaitGroup
		var applied, rejected atomic.Int32
		for i := range 6 {
			wg.Go(func() {
				res, e := repo.Apply(ctx, command(fmt.Sprintf("concurrent-%d", i), 30))
				if errors.Is(e, reseller.ErrBalance) {
					rejected.Add(1)
				} else if e == nil && res.Applied {
					applied.Add(1)
				}
			})
		}
		wg.Wait()
		require.EqualValues(t, 1, applied.Load())
		require.EqualValues(t, 5, rejected.Load())
		money("SELECT balance FROM users WHERE id=$1", "6", owner)
		money("SELECT balance FROM users WHERE id=$1", "52", c1)
		money("SELECT distribution FROM reseller_tenants WHERE id=$1", "16", tid)
		exec("UPDATE users SET balance=150 WHERE id=$1", owner)
		_, e := repo.Apply(ctx, command("too-large", 40))
		require.ErrorIs(t, e, reseller.ErrBalance)
		money("SELECT balance FROM users WHERE id=$1", "150", owner)
		money("SELECT balance FROM users WHERE id=$1", "52", c1)
		money("SELECT distribution FROM reseller_tenants WHERE id=$1", "16", tid)
		require.EqualValues(t, 0, id("SELECT count(*) FROM usage_billing_dedup WHERE request_id='too-large'"))
	})
	t.Run("withdraw_transfer_threshold_reservation_rejection_and_retry", func(t *testing.T) {
		for _, v := range []string{"99.99", "100"} {
			exec("UPDATE reseller_tenants SET distribution=$1 WHERE id=$2", v, tid)
			for _, a := range []string{"transfer", "withdraw"} {
				require.Error(t, store.Move(ctx, tid, owner, a, uuid.NewString(), "bank", decimal.NewFromInt(1)))
			}
		}
		exec("UPDATE reseller_tenants SET distribution=100.01 WHERE id=$1", tid)
		require.Error(t, store.Move(ctx, tid, owner, "withdraw", uuid.NewString(), "", decimal.NewFromInt(1)))
		op := uuid.NewString()
		for range 2 {
			require.NoError(t, store.Move(ctx, tid, owner, "withdraw", op, "bank", decimal.NewFromInt(10)))
		}
		money("SELECT distribution FROM reseller_tenants WHERE id=$1", "90.01", tid)
		fid := id("SELECT id FROM reseller_funds WHERE operation_id=$1", op)
		require.NoError(t, store.ResolveWithdrawal(ctx, tid, fid, second, "rejected", "return"))
		require.Error(t, store.ResolveWithdrawal(ctx, tid, fid, second, "rejected", "retry"))
		money("SELECT distribution FROM reseller_tenants WHERE id=$1", "100.01", tid)
		op = uuid.NewString()
		for range 2 {
			require.NoError(t, store.Move(ctx, tid, owner, "transfer", op, "", decimal.NewFromInt(10)))
		}
		money("SELECT balance FROM users WHERE id=$1", "160", owner)
		money("SELECT distribution FROM reseller_tenants WHERE id=$1", "90.01", tid)
	})
	t.Run("payment_confirmation_only_once", func(t *testing.T) {
		exec("UPDATE reseller_tenants SET distribution=135 WHERE id=$1", tid)
		op := uuid.NewString()
		require.NoError(t, store.Move(ctx, tid, owner, "withdraw", op, "bank", decimal.NewFromInt(25)))
		fid := id("SELECT id FROM reseller_funds WHERE operation_id=$1", op)
		require.Error(t, store.ResolveWithdrawal(ctx, other, fid, second, "paid", ""))
		require.NoError(t, store.ResolveWithdrawal(ctx, tid, fid, second, "paid", "offline receipt"))
		require.Error(t, store.ResolveWithdrawal(ctx, tid, fid, second, "paid", ""))
		require.Error(t, store.ResolveWithdrawal(ctx, tid, fid, second, "rejected", "retry"))
		money("SELECT distribution FROM reseller_tenants WHERE id=$1", "110", tid)
	})
	t.Run("revoke_sale_and_key_boundaries", func(t *testing.T) {
		require.Error(t, store.Brand(ctx, tid, reseller.Brand{RechargeURL: "http://localhost/purchase"}))
		require.NoError(t, store.Brand(ctx, tid, reseller.Brand{Name: "A", RechargeURL: "https://payments.example.org/store"}))
		require.NoError(t, store.SetStatus(ctx, tid, "sealed"))
		require.EqualValues(t, 0, id("SELECT count(*) FROM redeem_codes WHERE tenant_id=$1 AND status='unused'", tid))
		_, e := store.Quote(ctx, tid, c1, kid, gid)
		require.ErrorIs(t, e, reseller.ErrUnavailable)
		require.NoError(t, store.SetStatus(ctx, tid, "active"))
		require.EqualValues(t, 500, id("SELECT count(*) FROM redeem_codes WHERE tenant_id=$1 AND status='unused'", tid))
		_, e = store.Quote(ctx, other, c1, kid, gid)
		require.ErrorIs(t, e, reseller.ErrDenied)
		_, e = db.Exec("UPDATE users SET tenant_id=$1 WHERE id=$2", other, c1)
		require.Error(t, e)
		_, e = db.Exec("UPDATE api_keys SET user_id=$1 WHERE id=$2", c2, kid)
		require.Error(t, e)
	})
}
