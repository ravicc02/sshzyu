// Package reseller owns the tenant, inventory and wallet data. It never receives
// a client-supplied tenant identity on a customer or reseller operation.
package reseller

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
)

const (
	Fee           = 50
	Minimum       = 50
	OpenAt        = Fee + Minimum
	WithdrawAbove = 100
	LowStock      = 20
	StockTarget   = 100
)

var Faces = [...]int{1, 5, 10, 50, 100}

type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string      { return e.Message }
func invalid(message string) error  { return &Error{400, message} }
func conflict(message string) error { return &Error{409, message} }

var (
	ErrDenied      = &Error{403, "无权访问该站点的数据。"}
	ErrUnavailable = &Error{402, "站点维护中，请联系客服。"}
	ErrPrice       = &Error{409, "分组已停用或零售倍率低于拿货倍率。"}
	ErrBalance     = &Error{402, "账户余额不足。"}
	ErrMissing     = &Error{404, "记录不存在。"}
	ErrLocked      = &Error{429, "兑换尝试过于频繁，请稍后再试。"}
)

type Brand struct {
	Name         string `json:"name"`
	Logo         string `json:"logo"`
	Announcement string `json:"announcement"`
	QQ           string `json:"qq"`
	Wechat       string `json:"wechat"`
	Email        string `json:"email"`
	RechargeURL  string `json:"rechargeUrl"`
	// ApplicationReason is the reason given when the storefront was opened.
	ApplicationReason string `json:"applicationReason,omitempty"`
}

func (b Brand) Contact() string {
	parts := []string{}
	if b.QQ != "" {
		parts = append(parts, "QQ "+b.QQ)
	}
	if b.Wechat != "" {
		parts = append(parts, "微信 "+b.Wechat)
	}
	if b.Email != "" {
		parts = append(parts, b.Email)
	}
	return strings.Join(parts, " / ")
}

type Site struct {
	Mode    string `json:"mode"`
	ID      int64  `json:"tenant,omitempty"`
	Owner   string `json:"owner,omitempty"`
	OwnerID int64  `json:"-"`
	Host    string `json:"host,omitempty"`
	Status  string `json:"status,omitempty"`
	Brand   Brand  `json:"brand"`
	Target  string `json:"target,omitempty"`
	Enabled bool   `json:"enabled"`
}
type Store struct {
	DB         *sql.DB
	Redis      redis.UniversalClient
	MainHosts  map[string]bool
	Target     string
	Resolver   *net.Resolver
	Invalidate func(context.Context, int64)
	issueTLS   func(string) error
}

func New(db *sql.DB, r redis.UniversalClient) *Store {
	hosts := map[string]bool{"localhost": true, "127.0.0.1": true, "::1": true, "sshzyu.com": true, "www.sshzyu.com": true}
	for _, h := range strings.Split(os.Getenv("RESELLER_MAIN_HOSTS"), ",") {
		if h = Host(h); h != "" {
			hosts[h] = true
		}
	}
	target := Host(os.Getenv("RESELLER_CNAME_TARGET"))
	if target == "" {
		target = "edge.sshzyu.com"
	}
	resolver := net.DefaultResolver
	if addr := os.Getenv("RESELLER_DNS_SERVER"); addr != "" {
		resolver = &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			d := net.Dialer{Timeout: 3 * time.Second}
			return d.DialContext(ctx, network, addr)
		}}
	}
	return &Store{DB: db, Redis: r, MainHosts: hosts, Target: target, Resolver: resolver}
}
func Host(name string) string {
	name = strings.TrimSpace(strings.ToLower(name))
	if h, _, err := net.SplitHostPort(name); err == nil {
		name = h
	}
	return strings.TrimSuffix(name, ".")
}

type Scope struct {
	Store *Store
	Site  Site
}
type scopeKey struct{}

func WithScope(ctx context.Context, s Scope) context.Context {
	return context.WithValue(ctx, scopeKey{}, s)
}
func From(ctx context.Context) Scope { v, _ := ctx.Value(scopeKey{}).(Scope); return v }
func ID(ctx context.Context) int64   { return From(ctx).Site.ID }

// IsOwner reports whether uid is the storefront owner for this request host.
// The owner account lives on the main site (tenant_id IS NULL) but may log in
// to their own storefront.
func IsOwner(ctx context.Context, uid int64) bool {
	site := From(ctx).Site
	return site.ID > 0 && uid > 0 && site.OwnerID == uid
}

// Belongs reports whether a user record may authenticate on this site:
// tenant customers of this storefront, main-site users on the main site,
// or the storefront owner on their own storefront.
func Belongs(ctx context.Context, uid, userTenantID int64) bool {
	if userTenantID == ID(ctx) {
		return true
	}
	return userTenantID == 0 && IsOwner(ctx, uid)
}

// BrandName returns the tenant storefront brand for the request host, or ""
// on the main site. Resolve already falls back to the owner name.
func BrandName(ctx context.Context) string {
	site := From(ctx).Site
	if site.ID <= 0 {
		return ""
	}
	return strings.TrimSpace(site.Brand.Name)
}
func Ref(id int64) *int64 {
	if id > 0 {
		return &id
	}
	return nil
}
func Value(id *int64) int64 {
	if id == nil {
		return 0
	}
	return *id
}
func EmailNamespace(ctx context.Context) string {
	if id := ID(ctx); id > 0 {
		return fmt.Sprintf("email:tenant:%d", id)
	}
	return "email"
}
func (s *Store) Resolve(ctx context.Context, raw string) (Site, error) {
	host := Host(raw)
	if s.MainHosts[host] {
		return Site{Mode: "main", Target: s.Target}, nil
	}
	site := Site{Mode: "tenant", Host: host}
	var brand []byte
	err := s.DB.QueryRowContext(ctx, `SELECT t.id,u.id,coalesce(nullif(u.username,''),'店铺运营方'), t.brand,
  CASE WHEN t.status<>'active' THEN t.status WHEN u.status<>'active' OR u.balance<50 THEN 'paused' ELSE 'active' END
  FROM reseller_domains d JOIN reseller_tenants t ON t.id=d.tenant_id JOIN users u ON u.id=t.owner_id
  WHERE d.host=$1 AND d.verified_at IS NOT NULL AND u.deleted_at IS NULL`, host).Scan(&site.ID, &site.OwnerID, &site.Owner, &brand, &site.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return Site{Mode: "unbound", Host: host}, nil
	}
	if err != nil {
		return Site{}, err
	}
	if err = json.Unmarshal(brand, &site.Brand); err != nil {
		return Site{}, err
	}
	if site.Brand.Name == "" {
		site.Brand.Name = site.Owner
	}
	return site, nil
}
func (s *Store) clear(ctx context.Context, uid int64) {
	if s.Invalidate != nil {
		s.Invalidate(ctx, uid)
	}
}
func randomHex(n int) (string, error) {
	b := make([]byte, n)
	_, err := rand.Read(b)
	return strings.ToUpper(hex.EncodeToString(b)), err
}
func transaction(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
func (s *Store) Owned(ctx context.Context, uid int64) (int64, error) {
	var tid int64
	err := s.DB.QueryRowContext(ctx, `SELECT id FROM reseller_tenants WHERE owner_id=$1`, uid).Scan(&tid)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrDenied
	}
	return tid, err
}
func lockTenant(ctx context.Context, tx *sql.Tx, tid int64) (int64, string, error) {
	var owner int64
	var state string
	err := tx.QueryRowContext(ctx, `SELECT owner_id,status FROM reseller_tenants WHERE id=$1 FOR UPDATE`, tid).Scan(&owner, &state)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", ErrMissing
	}
	return owner, state, err
}

type Quote struct {
	TenantID, OwnerID, GroupID int64
	Take, Retail               decimal.Decimal
}

func (q Quote) Amounts(official float64) (debit, cost, margin decimal.Decimal) {
	base := decimal.NewFromFloat(official).Round(10)
	debit = base.Mul(q.Retail).Round(8)
	cost = base.Mul(q.Take).Round(8)
	margin = debit.Sub(cost)
	return
}

// Quote resolves the admission price for one tenant request. Retail is the
// customer's own group rate (user_group_rate_multipliers) when one is set,
// otherwise the tenant retail rate; either way debit = official * Retail and
// margin = debit - official * Take. A customer rate below the current take
// rate fails with ErrPrice, pausing only that customer and group.
func (s *Store) Quote(ctx context.Context, tid, uid, kid, gid int64) (*Quote, error) {
	q := &Quote{TenantID: tid, GroupID: gid}
	var enabled, funded bool
	err := s.DB.QueryRowContext(ctx, `SELECT r.owner_id,r.take,coalesce(cr.rate_multiplier,r.retail),t.status='active' AND u.balance>=50, c.balance>0
 FROM reseller_current_rates r JOIN reseller_tenants t ON t.id=r.tenant_id
 JOIN users u ON u.id=t.owner_id JOIN users c ON c.id=$2 AND c.tenant_id=t.id AND c.status='active' AND c.deleted_at IS NULL
 JOIN api_keys k ON k.id=$3 AND k.user_id=c.id AND k.tenant_id=t.id AND k.group_id=r.group_id AND k.deleted_at IS NULL
 LEFT JOIN user_group_rate_multipliers cr ON cr.user_id=c.id AND cr.group_id=r.group_id
 WHERE r.tenant_id=$1 AND r.group_id=$4`, tid, uid, kid, gid).Scan(&q.OwnerID, &q.Take, &q.Retail, &enabled, &funded)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDenied
	}
	if err != nil {
		return nil, err
	}
	if !enabled {
		return nil, ErrUnavailable
	}
	if !funded {
		return nil, ErrBalance
	}
	if q.Take.Sign() <= 0 || q.Retail.LessThan(q.Take) {
		return nil, ErrPrice
	}
	return q, nil
}
func (s *Store) CustomerRates(ctx context.Context, tid int64) (map[int64]float64, error) {
	return s.CustomerRatesFor(ctx, tid, 0)
}

// CustomerRatesFor returns the effective rate per group for one customer:
// their own group rate when set, otherwise the tenant retail rate. Groups
// whose effective rate is below the take rate are omitted (unavailable).
func (s *Store) CustomerRatesFor(ctx context.Context, tid, uid int64) (map[int64]float64, error) {
	rates := map[int64]float64{}
	rows, err := s.DB.QueryContext(ctx, `SELECT r.group_id,coalesce(cr.rate_multiplier,r.retail)
 FROM reseller_current_rates r
 LEFT JOIN user_group_rate_multipliers cr ON cr.user_id=$2 AND cr.group_id=r.group_id
 WHERE r.tenant_id=$1 AND coalesce(cr.rate_multiplier,r.retail)>=r.take AND r.take>0`, tid, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var rate float64
		if err = rows.Scan(&id, &rate); err != nil {
			return nil, err
		}
		rates[id] = rate
	}
	return rates, rows.Err()
}
func (s *Store) CheckGroup(ctx context.Context, tid, gid int64) bool {
	return s.CheckGroupFor(ctx, tid, 0, gid)
}
func (s *Store) CheckGroupFor(ctx context.Context, tid, uid, gid int64) bool {
	var ok bool
	return s.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM reseller_current_rates r
 LEFT JOIN user_group_rate_multipliers cr ON cr.user_id=$3 AND cr.group_id=r.group_id
 WHERE r.tenant_id=$1 AND r.group_id=$2 AND coalesce(cr.rate_multiplier,r.retail)>=r.take AND r.take>0)`, tid, gid, uid).Scan(&ok) == nil && ok
}
func validHTTPS(raw string) bool {
	if raw == "" {
		return true
	}
	u, err := url.Parse(raw)
	return err == nil && len(raw) <= 2048 && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && !strings.ContainsAny(raw, "\r\n\t \\")
}

var operationID = regexp.MustCompile(`^[a-zA-Z0-9_-]{12,80}$`)
