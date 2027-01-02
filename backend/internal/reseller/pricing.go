package reseller

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"

	"github.com/shopspring/decimal"
)

const (
	Token   = "token"
	Image   = "image"
	Request = "request"
	Second  = "second"
)

var ErrMeter = &Error{409, "缺少有效的计费数量、档位或接单报价，请联系管理员核对。"}
var ErrFloor = &Error{409, "该项售价低于当前拿货价，已暂停新调用。"}
var decimalText = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})([.][0-9]{1,10})?$`)
var hundred = decimal.NewFromInt(100)
var maxRate = decimal.NewFromInt(1000000)

func norm(v string) string { return strings.ToLower(strings.TrimSpace(v)) }
func Digest(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Prices crossing the panel boundary are decimal strings, including zero.
type Rule struct {
	Unit  string `json:"unit"`
	Model string `json:"model,omitempty"`
	Spec  string `json:"spec,omitempty"`
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

func (r Rule) validate() error {
	if r.Unit != Token && r.Unit != Image && r.Unit != Request && r.Unit != Second {
		return invalid("请选择真实计价单位。")
	}
	if len(r.Model) > 256 || len(r.Spec) > 96 || r.Model == "" && r.Spec != "" || r.Model != norm(r.Model) || r.Spec != norm(r.Spec) {
		return invalid("模型和规格范围不正确。")
	}
	if r.Kind == "clear" {
		return nil
	}
	if !decimalText.MatchString(r.Value) {
		return invalid("金额或倍率必须是非负十进制字符串，最多十位小数。")
	}
	v, _ := decimal.NewFromString(r.Value)
	switch r.Kind {
	case "follow":
		if !v.IsZero() {
			return invalid("跟随拿货无需设置金额。")
		}
	case "percent":
	case "multiplier":
		if r.Unit != Token || !validMultiplier(v) {
			return invalid("固定倍率仅适用于 Token，须大于零且最多四位小数。")
		}
	case "fixed", "add":
		if r.Unit == Token {
			return invalid("Token 不支持按件金额。")
		}
	default:
		return invalid("不支持该加价方式。")
	}
	return nil
}
func validMultiplier(v decimal.Decimal) bool {
	return v.IsPositive() && v.Equal(v.Round(4)) && v.LessThan(maxRate)
}

// Card is one actually measurable price component. Base is per unit for
// media. Token cards carry the raw per-million display prices separately.
type Card struct {
	Model       string                     `json:"model"`
	Alias       string                     `json:"alias,omitempty"`
	Unit        string                     `json:"unit"`
	Spec        string                     `json:"spec,omitempty"`
	Provider    string                     `json:"provider"`
	Capability  string                     `json:"capability"`
	Source      string                     `json:"source"`
	Base        *decimal.Decimal           `json:"base,omitempty"`
	TokenPrices map[string]decimal.Decimal `json:"tokenPrices,omitempty"`
	Issue       string                     `json:"issue,omitempty"`
}
type CardSource func(context.Context, []int64) (map[int64][]Card, error)

type Quote struct {
	TenantID, OwnerID, GroupID int64
	CustomerID, KeyID          int64
	Take, Retail               decimal.Decimal
	Legacy                     decimal.Decimal
	CustomerRate               *decimal.Decimal `json:",omitempty"`
	Rules                      []Rule           `json:",omitempty"`
	Version                    string
	Model                      string `json:",omitempty"`
	Cards                      []Card `json:",omitempty"`
	TaskKind, TaskID           string `json:",omitempty"`
	Lines                      []Line `json:",omitempty"`
}

// Line comes from the meter, before any group or customer multiplication.
type Line struct {
	Unit     string          `json:"unit"`
	Model    string          `json:"model"`
	Spec     string          `json:"spec,omitempty"`
	Source   string          `json:"source,omitempty"`
	Quantity decimal.Decimal `json:"quantity"`
	Base     decimal.Decimal `json:"base"`
}
type Charge struct {
	Base, Debit, Cost, Margin decimal.Decimal
	Multiplier                *decimal.Decimal
	Unit, Spec, Model         string
	Quantity                  decimal.Decimal
}

func (q Quote) RuleFor(unit, model, spec string) Rule {
	if q.CustomerRate != nil {
		return Rule{Unit: unit, Kind: "customer", Value: q.CustomerRate.String()}
	}
	base := q.Legacy
	if base.IsZero() {
		base = q.Retail
	}
	selected := Rule{Unit: unit, Kind: "legacy", Value: base.String()}
	best := -1
	for _, r := range q.Rules {
		if r.Unit != unit || r.Spec != "" && r.Spec != norm(spec) {
			continue
		}
		rank := 0
		if r.Model != "" {
			if r.Model != norm(model) {
				continue
			}
			rank = 1
		}
		if r.Spec != "" {
			rank++
		}
		if rank > best {
			best = rank
			selected = r
		}
	}
	return selected
}
func (q Quote) evaluate(l Line) (decimal.Decimal, *decimal.Decimal, error) {
	if !validMultiplier(q.Take) || l.Base.IsNegative() || !l.Quantity.IsPositive() {
		return decimal.Zero, nil, ErrMeter
	}
	r := q.RuleFor(l.Unit, l.Model, l.Spec)
	v, err := decimal.NewFromString(r.Value)
	if err != nil || v.IsNegative() {
		return decimal.Zero, nil, ErrPrice
	}
	cost := l.Base.Mul(q.Take)
	rate := q.Take
	switch r.Kind {
	case "customer", "legacy", "multiplier":
		rate = v
	case "follow":
	case "percent":
		if l.Unit != Token {
			return cost.Mul(hundred.Add(v)).Shift(-2), nil, nil
		}
		rate = q.Take.Mul(hundred.Add(v)).Shift(-2).Round(4)
	case "fixed", "add":
		if l.Unit != Image && l.Unit != Request && l.Unit != Second {
			return decimal.Zero, nil, ErrMeter
		}
		debit := v.Mul(l.Quantity)
		if r.Kind == "add" {
			debit = debit.Add(cost)
		}
		if debit.LessThan(cost) {
			return decimal.Zero, nil, ErrFloor
		}
		return debit, nil, nil
	default:
		return decimal.Zero, nil, ErrPrice
	}
	if rate.LessThan(q.Take) {
		return decimal.Zero, nil, ErrFloor
	}
	if !validMultiplier(rate) {
		return decimal.Zero, nil, ErrPrice
	}
	return l.Base.Mul(rate), &rate, nil
}

// Calculate rounds only the two totals. Rounding a per-unit debit before
// multiplying by the delivered count produces incorrect wallet amounts.
func (q Quote) Calculate(lines []Line) (Charge, error) {
	var c Charge
	if len(lines) == 0 {
		return c, ErrMeter
	}
	for i, l := range lines {
		if l.Unit != Token && l.Unit != Image && l.Unit != Request && l.Unit != Second && l.Unit != "other" {
			return c, ErrMeter
		}
		if l.Unit != "other" && !l.Quantity.IsInteger() {
			return c, ErrMeter
		}
		if l.Model == "" || !l.Quantity.IsPositive() {
			return c, ErrMeter
		}
		l.Base = l.Base.Round(10)
		debit, rate, err := q.evaluate(l)
		if err != nil {
			return c, err
		}
		if i == 0 {
			c.Unit = l.Unit
			c.Model = l.Model
			c.Spec = l.Spec
			c.Quantity = l.Quantity
			c.Multiplier = rate
		} else {
			c.Unit = "mixed"
			c.Spec = ""
			c.Quantity = decimal.NewFromInt(int64(len(lines)))
			c.Multiplier = nil
		}
		c.Debit = c.Debit.Add(debit)
		c.Base = c.Base.Add(l.Base)
	}
	c.Debit = c.Debit.Round(8)
	c.Cost = c.Base.Mul(q.Take).Round(8)
	c.Margin = c.Debit.Sub(c.Cost)
	if c.Margin.IsNegative() {
		return c, ErrFloor
	}
	return c, nil
}
func (q Quote) Charge(official float64, model string) (Charge, error) {
	if math.IsNaN(official) || math.IsInf(official, 0) || official < 0 {
		return Charge{}, ErrMeter
	}
	base := decimal.NewFromFloat(official).Round(10)
	lines := q.Lines
	if len(lines) == 0 {
		if len(q.Rules) > 0 || q.TaskID != "" {
			return Charge{}, ErrMeter
		}
		lines = []Line{{Unit: Token, Model: model, Base: base, Quantity: decimal.NewFromInt(1)}}
	}
	c, err := q.Calculate(lines)
	if err == nil && !c.Base.Equal(base) {
		return Charge{}, ErrMeter
	}
	return c, err
}

// Amounts remains the old multiplier-only API for existing callers.
func (q Quote) Amounts(official float64) (debit, cost, margin decimal.Decimal) {
	base := decimal.NewFromFloat(official).Round(10)
	debit = base.Mul(q.Retail).Round(8)
	cost = base.Mul(q.Take).Round(8)
	margin = debit.Sub(cost)
	return
}

type reader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

const ruleList = `coalesce((SELECT jsonb_agg(jsonb_build_object('model',p.model,'spec',p.spec,'unit',p.unit,'kind',p.kind,'value',p.value::text) ORDER BY p.unit,p.model,p.spec) FROM reseller_price_rules p WHERE p.tenant_id=r.tenant_id AND p.group_id=r.group_id),'[]'::jsonb)`

// One SQL snapshot binds the tenant, current user status, candidate membership,
// version and customer override. No mutable quote lives in an auth cache.
func (s *Store) Quote(ctx context.Context, tid, uid, kid, gid int64) (*Quote, error) {
	return s.quote(ctx, tid, uid, kid, gid, true)
}
func (s *Store) quote(ctx context.Context, tid, uid, kid, gid int64, requireFunds bool) (*Quote, error) {
	q := &Quote{TenantID: tid, CustomerID: uid, KeyID: kid, GroupID: gid}
	var enabled, funded bool
	var rules []byte
	var version string
	var customer decimal.NullDecimal
	err := s.DB.QueryRowContext(ctx, `SELECT r.owner_id,r.take,r.legacy_retail,coalesce(cr.rate_multiplier,r.retail),cr.rate_multiplier,
 r.owner_active AND r.serving,c.balance>0,`+ruleList+`,concat_ws('/',r.generation,l.updated_at,g.updated_at)
 FROM reseller_editable_rates r JOIN groups g ON g.id=r.group_id LEFT JOIN reseller_group_listings l USING(tenant_id,group_id)
 JOIN users c ON c.id=$2 AND (c.tenant_id=r.tenant_id OR c.id=r.owner_id) AND c.status='active' AND c.deleted_at IS NULL
 JOIN api_keys k ON k.id=$3 AND k.user_id=c.id AND (k.tenant_id=r.tenant_id OR c.id=r.owner_id AND k.tenant_id IS NULL) AND k.deleted_at IS NULL AND k.status='active'
 JOIN groups primary_group ON primary_group.id=k.group_id
 LEFT JOIN user_group_rate_multipliers cr ON cr.user_id=c.id AND cr.group_id=r.group_id AND c.tenant_id=r.tenant_id
 WHERE r.tenant_id=$1 AND r.group_id=$4 AND (r.listed OR r.owner_id=$2) AND (k.expires_at IS NULL OR k.expires_at>now())
 AND (CASE WHEN k.smart_routing AND jsonb_array_length(k.route_group_ids)>0 THEN
   k.route_group_ids->0=to_jsonb(k.group_id) AND k.route_group_ids @> jsonb_build_array(r.group_id)
   AND g.platform=primary_group.platform AND g.platform<>'composite' ELSE k.group_id=r.group_id END)`, tid, uid, kid, gid).Scan(&q.OwnerID, &q.Take, &q.Legacy, &q.Retail, &customer, &enabled, &funded, &rules, &version)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDenied
	}
	if err != nil {
		return nil, err
	}
	if !enabled {
		return nil, ErrUnavailable
	}
	if requireFunds && !funded {
		return nil, ErrBalance
	}
	if customer.Valid {
		q.CustomerRate = &customer.Decimal
	}
	if err = json.Unmarshal(rules, &q.Rules); err != nil {
		return nil, err
	}
	if uid == q.OwnerID {
		ownerSelfUse(q)
	}
	if !validMultiplier(q.Take) || !q.hasOffer() {
		return nil, ErrPrice
	}
	q.Version = Digest([]any{version, q})
	return q, nil
}

// ownerSelfUse reprices a quote for the shop owner: take price on every
// unit, zero margin, no customer-rate override.
func ownerSelfUse(q *Quote) {
	q.Retail, q.Legacy, q.CustomerRate = q.Take, q.Take, nil
	q.Rules = []Rule{{Unit: Token, Kind: "follow", Value: "0"}, {Unit: Image, Kind: "follow", Value: "0"}, {Unit: Request, Kind: "follow", Value: "0"}, {Unit: Second, Kind: "follow", Value: "0"}}
}
func (q Quote) hasOffer() bool {
	if q.CustomerRate != nil {
		return !q.CustomerRate.LessThan(q.Take)
	}
	if q.Retail.GreaterThanOrEqual(q.Take) && q.Retail.LessThan(maxRate) {
		return true
	}
	for _, rule := range q.Rules {
		if rule.Unit != Token || rule.Model != "" {
			return true
		}
	}
	return false
}
func (s *Store) CustomerRates(ctx context.Context, tid int64) (map[int64]float64, error) {
	return s.CustomerRatesFor(ctx, tid, 0)
}
func (s *Store) CheckGroup(ctx context.Context, tid, gid int64) bool {
	return s.CheckGroupFor(ctx, tid, 0, gid)
}
func conflictGroup(id int64) error {
	return conflict(fmt.Sprintf("分组 #%d 已变化，请重新读取后核对本次修改。", id))
}
