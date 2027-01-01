package reseller

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/shopspring/decimal"
)

type CatalogFilter struct {
	Page, Limit                                int
	Group                                      int64
	Provider, Capability, Unit, Status, Search string
}
type CatalogRow struct {
	ID           int64           `json:"id"`
	Name         string          `json:"name"`
	Platform     string          `json:"platform"`
	Exclusive    bool            `json:"exclusive"`
	Scope        string          `json:"scope,omitempty"`
	Providers    []string        `json:"providers"`
	Capabilities []string        `json:"capabilities"`
	Units        []string        `json:"units"`
	Models       int             `json:"models"`
	Granted      int             `json:"granted,omitempty"`
	Published    int             `json:"published,omitempty"`
	Nominees     []int64         `json:"nominees,omitempty"`
	Authorized   bool            `json:"authorized"`
	Nominated    bool            `json:"nominated,omitempty"`
	Selected     bool            `json:"selected,omitempty"`
	Excluded     bool            `json:"excluded,omitempty"`
	MainAllowed  bool            `json:"mainAllowed,omitempty"`
	SiteOnly     bool            `json:"siteOnly,omitempty"`
	Take         decimal.Decimal `json:"take"`
	TakeSource   string          `json:"takeSource"`
	Retail       decimal.Decimal `json:"retail"`
	Legacy       decimal.Decimal `json:"legacy"`
	Priced       bool            `json:"priced"`
	Listed       bool            `json:"listed"`
	Status       string          `json:"status"`
	Customers    int             `json:"customers"`
	Rules        []Rule          `json:"rules"`
	Version      string          `json:"version"`
	Issue        string          `json:"issue,omitempty"`
	Items        []Item          `json:"items,omitempty"`
}
type Item struct {
	Card
	Take   *decimal.Decimal `json:"take,omitempty"`
	Price  *decimal.Decimal `json:"price,omitempty"`
	Margin *decimal.Decimal `json:"margin,omitempty"`
	Markup *decimal.Decimal `json:"markup,omitempty"`
	Rule   Rule             `json:"rule"`
}
type CatalogPage struct {
	Rows        []CatalogRow   `json:"rows"`
	Total       int            `json:"total"`
	Counts      map[string]int `json:"counts"`
	Providers   []string       `json:"providers"`
	Mode        string         `json:"mode,omitempty"`
	ModeVersion string         `json:"modeVersion,omitempty"`
}

func (r CatalogRow) quote() Quote {
	return Quote{GroupID: r.ID, Take: r.Take, Retail: r.Retail, Legacy: r.Legacy, Rules: r.Rules, Version: r.Version}
}
func (q Quote) Item(c Card) Item {
	it := Item{Card: c, Rule: q.RuleFor(c.Unit, c.Model, c.Spec)}
	if c.Issue != "" {
		return it
	}
	if c.Base == nil || c.Unit == Token && len(c.TokenPrices) == 0 {
		it.Issue = "缺少可用价卡"
		return it
	}
	take := c.Base.Mul(q.Take)
	it.Take = &take
	debit, _, err := q.evaluate(Line{Unit: c.Unit, Model: c.Model, Spec: c.Spec, Base: *c.Base, Quantity: decimal.NewFromInt(1)})
	if err != nil {
		it.Issue = err.Error()
		return it
	}
	it.Price = &debit
	delta := debit.Sub(take)
	it.Margin = &delta
	if take.IsPositive() {
		pct := delta.Mul(hundred).Div(take).Round(4)
		it.Markup = &pct
	}
	return it
}
func (r *CatalogRow) populate(cards []Card) {
	modelNames := map[string]bool{}
	providers, capabilities := len(r.Providers) == 0, len(r.Capabilities) == 0
	q := r.quote()
	valid := 0
	for _, c := range cards {
		if providers {
			r.Providers = appendUnique(r.Providers, c.Provider)
		}
		if capabilities {
			r.Capabilities = appendUnique(r.Capabilities, c.Capability)
		}
		r.Units = appendUnique(r.Units, c.Unit)
		it := q.Item(c)
		r.Items = append(r.Items, it)
		if it.Issue == "" {
			valid++
			modelNames[c.Model] = true
		}
	}
	r.Models = len(modelNames)
	if r.Units == nil {
		r.Units = []string{}
	}
	if len(r.Providers) == 0 {
		r.Providers = []string{"待分类"}
	}
	if r.Capabilities == nil {
		r.Capabilities = []string{}
	}
	if len(cards) == 0 {
		r.Issue = "没有可解析的可调用模型"
	} else if valid == 0 {
		r.Issue = "没有合法报价"
	} else if valid < len(cards) {
		r.Issue = fmt.Sprintf("%d 项缺价或低于拿货价", len(cards)-valid)
	}
	if !validMultiplier(r.Take) {
		r.Issue = "拿货倍率不可用"
	}
	if r.Authorized && r.Issue != "" {
		r.Status = "issue"
	}
}
func appendUnique[T comparable](v []T, x T) []T {
	if !slices.Contains(v, x) {
		return append(v, x)
	}
	return v
}
func pageBounds(page, limit, n int) (int, int) {
	if limit < 1 {
		limit = 20
	}
	limit = min(limit, 100)
	start := min(max(0, page-1), n) * limit
	return min(start, n), min(start+limit, n)
}

// The same directory drives all three panels. The global view doesn't expose
// store prices, and the owner projection omits other stores and exceptions.
const catalogSQL = `SELECT jsonb_build_object('id',g.id,'name',g.name,'platform',g.platform,'exclusive',g.is_exclusive,
 'scope',coalesce(c.scope,CASE WHEN g.is_exclusive THEN 'selected' ELSE 'all' END),
 'providers',coalesce(c.providers,'{}'),'capabilities',coalesce(c.capabilities,'{}'),
 'take',coalesce(a.take,c.take,g.rate_multiplier)::text,'takeSource',coalesce(a.take_source,CASE WHEN c.take IS NULL THEN 'group' ELSE 'catalog' END),
 'retail',coalesce(r.retail,a.take,c.take,g.rate_multiplier)::text,'legacy',coalesce(r.legacy_retail,a.take,c.take,g.rate_multiplier)::text,
 'priced',coalesce(r.priced,false),'authorized',coalesce(a.authorized,false),'selected',coalesce(a.selected,false),
 'mainAllowed',coalesce(a.main_allowed,false),'nominated',coalesce(a.nominated,false),'excluded',coalesce(a.excluded,false),'siteOnly',coalesce(a.site_only,false),
 'listed',coalesce(r.listed,false),'status',CASE WHEN $1=0 THEN coalesce(c.scope,CASE WHEN g.is_exclusive THEN 'selected' ELSE 'all' END)
 WHEN r.tenant_id IS NULL THEN 'denied' ELSE r.listing END,
 'granted',CASE WHEN $1=0 THEN (SELECT count(*) FROM reseller_editable_rates x WHERE x.group_id=g.id) ELSE 0 END,
 'published',CASE WHEN $1=0 THEN (SELECT count(*) FROM reseller_editable_rates x WHERE x.group_id=g.id AND x.listed) ELSE 0 END,
 'nominees',CASE WHEN $1=0 THEN (SELECT jsonb_agg(x.tenant_id ORDER BY x.tenant_id) FROM reseller_group_grants x WHERE x.group_id=g.id AND x.nominated) ELSE NULL END,
 'customers',(SELECT count(*) FROM user_group_rate_multipliers cr JOIN users cu ON cu.id=cr.user_id WHERE cu.tenant_id=$1 AND cu.deleted_at IS NULL AND cr.group_id=g.id AND cr.rate_multiplier IS NOT NULL),
 'rules',` + ruleList + `,'version',concat_ws('/',g.updated_at,c.updated_at,a.generation,a.allocation_mode,l.updated_at,
 (SELECT max(updated_at) FROM reseller_price_rules p WHERE p.group_id=g.id AND p.tenant_id=$1)))
 FROM groups g LEFT JOIN reseller_catalog_groups c ON c.group_id=g.id
 LEFT JOIN reseller_group_access a ON a.group_id=g.id AND a.tenant_id=$1
 LEFT JOIN reseller_editable_rates r ON r.group_id=g.id AND r.tenant_id=$1
 LEFT JOIN reseller_group_listings l ON l.group_id=g.id AND l.tenant_id=$1
 WHERE g.status='active' AND g.subscription_type='standard' AND g.deleted_at IS NULL AND ($2 OR a.authorized)
 AND ($3::jsonb IS NULL OR $3::jsonb @> jsonb_build_array(g.id)) ORDER BY g.sort_order,g.id`

func catalogRows(ctx context.Context, db reader, tid int64, admin bool, ids []int64) ([]CatalogRow, error) {
	var filter any
	if ids != nil {
		data, _ := json.Marshal(ids)
		filter = string(data)
	}
	rows, err := db.QueryContext(ctx, catalogSQL, tid, admin, filter)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CatalogRow{}
	for rows.Next() {
		var raw []byte
		var r CatalogRow
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(raw, &r); err != nil {
			return nil, err
		}
		if !admin {
			r.Nominees = nil
			r.Scope = ""
			r.SiteOnly = false
			r.MainAllowed = false
			r.Nominated = false
			r.Selected = false
			r.Excluded = false
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
func catalogMode(ctx context.Context, db reader, tid int64) (string, string, error) {
	if tid == 0 {
		return "", "", nil
	}
	var mode, version string
	err := db.QueryRowContext(ctx, `SELECT allocation_mode,coalesce((SELECT max(id) FROM reseller_pricing_events WHERE tenant_id=t.id AND action='mode'),0)::text FROM reseller_tenants t WHERE id=$1`, tid).Scan(&mode, &version)
	if err == sql.ErrNoRows {
		return "", "", ErrMissing
	}
	return mode, Digest([]any{tid, mode, version}), err
}
func (s *Store) panelCards(ctx context.Context, rows []CatalogRow) (map[int64][]Card, error) {
	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	if len(ids) == 0 {
		return map[int64][]Card{}, nil
	}
	if s.Cards == nil {
		return nil, ErrUnavailable
	}
	return s.Cards(ctx, ids)
}
func (s *Store) Catalog(ctx context.Context, tid int64, admin bool, f CatalogFilter) (CatalogPage, error) {
	page := CatalogPage{Rows: []CatalogRow{}, Counts: map[string]int{}, Providers: []string{}}
	if !admin && tid <= 0 {
		return page, ErrDenied
	}
	var err error
	page.Mode, page.ModeVersion, err = catalogMode(ctx, s.DB, tid)
	if err != nil {
		return page, err
	}
	var ids []int64
	if f.Group > 0 {
		ids = []int64{f.Group}
	}
	rows, err := catalogRows(ctx, s.DB, tid, admin, ids)
	if err != nil {
		return page, err
	}
	cards, err := s.panelCards(ctx, rows)
	if err != nil {
		return page, err
	}
	for _, r := range rows {
		r.Version = Digest([]any{r, cards[r.ID]})
		r.populate(cards[r.ID])
		for _, p := range r.Providers {
			page.Providers = appendUnique(page.Providers, p)
		}
		if f.Provider != "" && !slices.Contains(r.Providers, f.Provider) || f.Unit != "" && !slices.Contains(r.Units, f.Unit) || f.Capability != "" && !slices.Contains(r.Capabilities, f.Capability) {
			continue
		}
		if term := norm(f.Search); term != "" && !strings.Contains(norm(r.Name), term) && !slices.ContainsFunc(r.Items, func(v Item) bool { return strings.Contains(norm(v.Model+" "+v.Alias), term) }) {
			continue
		}
		page.Counts["all_rows"]++
		page.Counts[r.Status]++
		if f.Status != "" && r.Status != f.Status {
			continue
		}
		if f.Group == 0 {
			r.Items = nil
		}
		page.Rows = append(page.Rows, r)
	}
	page.Total = len(page.Rows)
	lo, hi := pageBounds(f.Page, f.Limit, page.Total)
	page.Rows = page.Rows[lo:hi]
	if f.Group > 0 && page.Total == 0 {
		return page, ErrMissing
	}
	sort.Strings(page.Providers)
	return page, nil
}
func (s *Store) CatalogHistory(ctx context.Context, tid int64, admin bool, page int) ([]Row, error) {
	if !admin && tid <= 0 {
		return nil, ErrDenied
	}
	return query(ctx, s.DB, `SELECT jsonb_build_object('id',e.id,'time',e.created_at,'group',g.name,'groupId',e.group_id,'action',e.action,'reason',e.reason,'before',e.before_value,'after',e.after_value,'actor',e.actor_id,'tenant',e.tenant_id)
 FROM reseller_pricing_events e LEFT JOIN groups g ON g.id=e.group_id WHERE ($1::bigint=0 OR e.tenant_id=$1) ORDER BY e.id DESC LIMIT 30 OFFSET $2`, tid, max(0, min(page-1, 100000))*30)
}
