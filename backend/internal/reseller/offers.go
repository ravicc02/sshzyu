package reseller

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/shopspring/decimal"
)

// SaleItem is the sole client-facing projection. No rules, costs, exception
// lists, routes or service account IDs are part of this contract.
type SaleItem struct {
	Model       string                     `json:"model"`
	Unit        string                     `json:"unit"`
	Spec        string                     `json:"spec,omitempty"`
	Price       decimal.Decimal            `json:"price"`
	TokenPrices map[string]decimal.Decimal `json:"token_prices,omitempty"`
}

func (q Quote) Offers() []SaleItem {
	result := []SaleItem{}
	for _, c := range q.Cards {
		it := q.Item(c)
		if it.Issue != "" || it.Price == nil {
			continue
		}
		x := SaleItem{Model: c.Model, Spec: c.Spec, Unit: c.Unit, Price: *it.Price}
		if c.Unit == Token {
			x.TokenPrices = map[string]decimal.Decimal{}
			for k, v := range c.TokenPrices {
				x.TokenPrices[k] = v.Mul(x.Price)
			}
		}
		result = append(result, x)
	}
	return result
}
func (q Quote) Models() []string {
	out := []string{}
	for _, item := range q.Offers() {
		out = appendUnique(out, item.Model)
	}
	slices.Sort(out)
	return out
}
func (s *Store) CustomerQuotes(ctx context.Context, tid, uid int64, ids []int64) (map[int64]Quote, error) {
	if s == nil || s.DB == nil || tid <= 0 || uid < 0 || ID(ctx) != 0 && ID(ctx) != tid {
		return nil, ErrDenied
	}
	var filter any
	if ids != nil {
		raw, _ := json.Marshal(ids)
		filter = string(raw)
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT r.group_id,r.owner_id,r.take,r.legacy_retail,coalesce(cr.rate_multiplier,r.retail),cr.rate_multiplier,`+ruleList+`
 FROM reseller_editable_rates r LEFT JOIN users c ON c.id=$2 AND c.tenant_id=r.tenant_id AND c.deleted_at IS NULL AND c.status='active'
 LEFT JOIN user_group_rate_multipliers cr ON cr.user_id=c.id AND cr.group_id=r.group_id
 WHERE r.tenant_id=$1 AND (r.listed OR r.owner_id=$2) AND r.serving AND r.owner_active AND r.take>0 AND ($2=0 OR c.id IS NOT NULL OR r.owner_id=$2)
 AND ($3::jsonb IS NULL OR $3::jsonb @> jsonb_build_array(r.group_id))`, tid, uid, filter)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]Quote{}
	wanted := []int64{}
	for rows.Next() {
		q := Quote{TenantID: tid, CustomerID: uid}
		var cr decimal.NullDecimal
		var rules []byte
		if err = rows.Scan(&q.GroupID, &q.OwnerID, &q.Take, &q.Legacy, &q.Retail, &cr, &rules); err != nil {
			return nil, err
		}
		if cr.Valid {
			q.CustomerRate = &cr.Decimal
		}
		if uid > 0 && q.OwnerID == uid {
			// Owner self-use: every authorized group at take price, listed or
			// not. Retail=take and follow rules make margin exactly zero.
			ownerSelfUse(&q)
		}
		if err = json.Unmarshal(rules, &q.Rules); err != nil {
			return nil, err
		}
		if !q.hasOffer() {
			if err = s.ReportPriceIssue(ctx, q, Card{}, ErrFloor.Message); err != nil {
				return nil, err
			}
			continue
		}
		out[q.GroupID] = q
		wanted = append(wanted, q.GroupID)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	if len(wanted) == 0 {
		return out, nil
	}
	if s.Cards == nil {
		return nil, ErrUnavailable
	}
	cards, err := s.Cards(ctx, wanted)
	if err != nil {
		return nil, err
	}
	for id, q := range out {
		q.Cards = cards[id]
		if len(q.Offers()) == 0 {
			delete(out, id)
			continue
		}
		out[id] = q
	}
	return out, nil
}
func (s *Store) CustomerRatesFor(ctx context.Context, tid, uid int64) (map[int64]float64, error) {
	offers, err := s.CustomerQuotes(ctx, tid, uid, nil)
	if err != nil {
		return nil, err
	}
	out := map[int64]float64{}
	for id, q := range offers {
		out[id] = q.Retail.InexactFloat64()
	}
	return out, nil
}
func (s *Store) CheckGroupFor(ctx context.Context, tid, uid, gid int64) bool {
	quotes, err := s.CustomerQuotes(ctx, tid, uid, []int64{gid})
	_, ok := quotes[gid]
	return err == nil && ok
}

// Freeze copies only price data for the final public model and its aliases.
// Unknown specs are authorized conservatively when one of them is suspended.
func (s *Store) Freeze(ctx context.Context, q Quote, model, spec string) (*Quote, error) {
	if s == nil || s.Cards == nil || q.GroupID <= 0 || q.TenantID != ID(ctx) {
		return nil, ErrDenied
	}
	cards, err := s.Cards(ctx, []int64{q.GroupID})
	if err != nil {
		return nil, err
	}
	q.Model = strings.TrimSpace(model)
	q.Cards = nil
	match := false
	for _, card := range cards[q.GroupID] {
		if norm(card.Model) == norm(model) {
			match = true
			break
		}
	}
	for _, card := range cards[q.GroupID] {
		if model != "" && norm(card.Model) != norm(model) && (match || norm(card.Alias) != norm(model)) {
			continue
		}
		q.Cards = append(q.Cards, card)
	}
	if len(q.Cards) == 0 {
		return nil, ErrPrice
	}
	if q.Model != "" {
		knownSpec := spec != "" && slices.ContainsFunc(q.Cards, func(c Card) bool { return norm(c.Spec) == norm(spec) })
		valid := false
		for _, c := range q.Cards {
			if knownSpec && norm(c.Spec) != norm(spec) {
				continue
			}
			it := q.Item(c)
			if it.Issue != "" {
				if err = s.ReportPriceIssue(ctx, q, c, it.Issue); err != nil {
					return nil, err
				}
				return nil, ErrPrice
			}
			valid = true
		}
		if !valid {
			return nil, ErrPrice
		}
	}
	if len(q.Offers()) == 0 {
		return nil, ErrPrice
	}
	q.Version = Digest([]any{q.Version, q.Cards})
	return &q, nil
}
func (q Quote) CardFor(model, unit, spec string) (Card, error) {
	var best Card
	score := -1
	for _, c := range q.Cards {
		if unit != "" && c.Unit != unit {
			continue
		}
		rank := 0
		switch {
		case norm(model) == norm(c.Model):
			rank = 4
		case c.Alias != "" && norm(model) == norm(c.Alias):
			rank = 2
		case q.Model != "" && norm(c.Model) == norm(q.Model):
			rank = 1
		default:
			continue
		}
		if c.Spec != "" {
			if norm(spec) != norm(c.Spec) {
				continue
			}
			rank++
		}
		if rank > score {
			score = rank
			best = c
		}
	}
	if score < 0 || best.Base == nil || best.Issue != "" {
		return Card{}, ErrMeter
	}
	return best, nil
}
func (q Quote) FrozenLine(model, unit, spec string, quantity int) (Line, error) {
	if quantity <= 0 {
		return Line{}, ErrMeter
	}
	c, err := q.CardFor(model, unit, spec)
	if err != nil {
		return Line{}, err
	}
	qty := decimal.NewFromInt(int64(quantity))
	base := c.Base.Mul(qty)
	if c.Unit == Token {
		price, ok := c.TokenPrices["output"]
		if !ok || !price.IsPositive() {
			return Line{}, ErrMeter
		}
		base = price.Mul(qty).Shift(-6)
	}
	return Line{Model: c.Model, Spec: c.Spec, Unit: c.Unit, Base: base.Round(10), Quantity: qty, Source: c.Source}, nil
}
func (q Quote) ValidateBinding(tid, uid, kid, gid int64) error {
	if q.TenantID != tid || q.CustomerID != uid || q.KeyID != kid || q.GroupID != gid || q.Version == "" {
		return fmt.Errorf("%w: group or task does not match", ErrDenied)
	}
	return nil
}
