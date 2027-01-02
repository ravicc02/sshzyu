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

type CatalogEdit struct {
	Group        int64     `json:"group"`
	Version      string    `json:"version"`
	Scope        string    `json:"scope,omitempty"`
	Nominees     *[]int64  `json:"nominees,omitempty"`
	Append       []int64   `json:"append,omitempty"`
	Access       string    `json:"access,omitempty"`
	SiteOnly     bool      `json:"siteOnly,omitempty"`
	Take         *string   `json:"take,omitempty"`
	Providers    *[]string `json:"providers,omitempty"`
	Capabilities *[]string `json:"capabilities,omitempty"`
	Listing      *bool     `json:"listing,omitempty"`
	ConfirmZero  bool      `json:"confirmZero,omitempty"`
	Rules        []Rule    `json:"rules,omitempty"`
}
type CatalogPatch struct {
	Operation   string        `json:"operation"`
	Reason      string        `json:"reason"`
	Preview     string        `json:"preview,omitempty"`
	Mode        string        `json:"mode,omitempty"`
	ModeVersion string        `json:"modeVersion,omitempty"`
	Edits       []CatalogEdit `json:"edits"`
}
type Impact struct {
	Tenant    int64      `json:"tenant"`
	Group     int64      `json:"group"`
	Name      string     `json:"name"`
	Before    grantState `json:"before"`
	After     grantState `json:"after"`
	Keys      int        `json:"keys"`
	Prices    int        `json:"prices"`
	Customers int        `json:"customers"`
	Paused    int        `json:"paused"`
	Tasks     int        `json:"tasks"`
}
type ChangePreview struct {
	Added     int      `json:"added"`
	Withdrawn int      `json:"withdrawn"`
	Listed    int      `json:"listed"`
	Keys      int      `json:"keys"`
	Prices    int      `json:"prices"`
	Customers int      `json:"customers"`
	Tasks     int      `json:"tasks"`
	Paused    int      `json:"paused"`
	Changes   []Impact `json:"changes"`
	Token     string   `json:"token"`
}
type grantState struct {
	Authorized bool            `json:"authorized"`
	Listed     bool            `json:"listed"`
	Nominated  bool            `json:"nominated"`
	Selected   bool            `json:"selected"`
	Excluded   bool            `json:"excluded"`
	SiteOnly   bool            `json:"siteOnly"`
	Mode       string          `json:"mode"`
	Scope      string          `json:"scope"`
	Take       decimal.Decimal `json:"take"`
	TakeSource string          `json:"takeSource"`
	Retail     decimal.Decimal `json:"retail"`
	Legacy     decimal.Decimal `json:"legacy"`
	Rules      []Rule          `json:"rules"`
}
type relation struct {
	Tenant, Owner, Group               int64
	Name                               string
	Main, Exclusive, LegacyOwner       bool
	Default                            decimal.Decimal
	OwnerRate, Override, Global, Price decimal.NullDecimal
	State                              grantState
	Keys                               []int64
	Customers                          []decimal.Decimal
	Tasks                              int
}

func (v grantState) permission(main, exclusive bool) bool {
	return (v.Scope == "all" && !exclusive || v.Scope == "selected" && v.Nominated) &&
		(main || v.SiteOnly && v.Nominated) && !v.Excluded && (v.Mode == "inherit" || v.Selected)
}
func (v grantState) quote() Quote {
	return Quote{Take: v.Take, Retail: v.Retail, Legacy: v.Legacy, Rules: v.Rules}
}
func (v *grantState) refresh(rel relation) {
	v.Authorized = v.permission(rel.Main, rel.Exclusive)
	if !v.Authorized {
		v.Listed = false
	}
	v.Take, v.TakeSource = rel.Default, "group"
	if rel.Global.Valid {
		v.Take, v.TakeSource = rel.Global.Decimal, "catalog"
	}
	if rel.LegacyOwner && rel.OwnerRate.Valid {
		v.Take, v.TakeSource = rel.OwnerRate.Decimal, "legacy"
	}
	if rel.Override.Valid {
		v.Take, v.TakeSource = rel.Override.Decimal, "tenant"
	}
	v.Legacy = v.Take
	if rel.Price.Valid {
		v.Legacy = rel.Price.Decimal
	}
	v.Retail = v.Legacy
	for _, r := range v.Rules {
		if r.Unit == Token && r.Model == "" {
			value, _ := decimal.NewFromString(r.Value)
			switch r.Kind {
			case "percent":
				v.Retail = v.Take.Mul(hundred.Add(value)).Shift(-2).Round(4)
			case "multiplier":
				v.Retail = value
			case "follow":
				v.Retail = v.Take
			}
		}
	}
}
func relations(ctx context.Context, tx *sql.Tx, tid int64, ids []int64) ([]relation, error) {
	raw, _ := json.Marshal(ids)
	rows, err := tx.QueryContext(ctx, `SELECT r.tenant_id,r.owner_id,r.group_id,r.name,r.main_allowed,r.is_exclusive,r.allocation_mode,r.scope,
 r.nominated,r.selected,r.excluded,r.site_only,r.authorized,coalesce(l.state='listed' AND l.confirmed_generation=r.generation,false),
 g.rate_multiplier,c.take,a.take,coalesce(a.legacy_owner_rate,false),ur.rate_multiplier,p.retail,`+ruleList+`,
 coalesce((SELECT jsonb_agg(k.id ORDER BY k.id) FROM api_keys k WHERE k.tenant_id=r.tenant_id AND k.deleted_at IS NULL
   AND (k.group_id=r.group_id OR k.smart_routing AND k.route_group_ids @> jsonb_build_array(r.group_id))),'[]'),
 coalesce((SELECT jsonb_agg(cr.rate_multiplier ORDER BY cr.user_id) FROM user_group_rate_multipliers cr JOIN users cu ON cu.id=cr.user_id
   WHERE cu.tenant_id=r.tenant_id AND cu.deleted_at IS NULL AND cr.group_id=r.group_id AND cr.rate_multiplier IS NOT NULL),'[]'),
 (SELECT count(*) FROM reseller_task_quotes j WHERE j.tenant_id=r.tenant_id AND j.group_id=r.group_id AND j.state IN ('accepted','review'))
 FROM reseller_group_access r JOIN groups g ON g.id=r.group_id LEFT JOIN reseller_catalog_groups c ON c.group_id=r.group_id
 LEFT JOIN reseller_group_grants a ON a.tenant_id=r.tenant_id AND a.group_id=r.group_id
 LEFT JOIN reseller_prices p ON p.tenant_id=r.tenant_id AND p.group_id=r.group_id
 LEFT JOIN user_group_rate_multipliers ur ON ur.user_id=r.owner_id AND ur.group_id=r.group_id
 LEFT JOIN reseller_group_listings l ON l.tenant_id=r.tenant_id AND l.group_id=r.group_id
 WHERE ($1::bigint=0 OR r.tenant_id=$1) AND $2::jsonb @> jsonb_build_array(r.group_id) ORDER BY r.tenant_id,r.group_id`, tid, string(raw))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []relation{}
	for rows.Next() {
		var v relation
		var rules, keys, customers []byte
		a := &v.State
		if err = rows.Scan(&v.Tenant, &v.Owner, &v.Group, &v.Name, &v.Main, &v.Exclusive, &a.Mode, &a.Scope, &a.Nominated, &a.Selected, &a.Excluded, &a.SiteOnly, &a.Authorized, &a.Listed, &v.Default, &v.Global, &v.Override, &v.LegacyOwner, &v.OwnerRate, &v.Price, &rules, &keys, &customers, &v.Tasks); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(rules, &a.Rules); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(keys, &v.Keys); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(customers, &v.Customers); err != nil {
			return nil, err
		}
		a.refresh(v)
		out = append(out, v)
	}
	return out, rows.Err()
}
func parseTake(raw *string) (decimal.NullDecimal, error) {
	if raw == nil || *raw == "" {
		return decimal.NullDecimal{}, nil
	}
	v, err := decimal.NewFromString(*raw)
	if err != nil || !decimalText.MatchString(*raw) || !validMultiplier(v) {
		return decimal.NullDecimal{}, invalid("拿货倍率须大于零，最多四位小数。")
	}
	return decimal.NewNullDecimal(v), nil
}
func validateEdit(e CatalogEdit, admin, global bool, r CatalogRow, tenants map[int64]bool) error {
	if e.Group <= 0 || e.Version == "" {
		return invalid("缺少分组或价格版本。")
	}
	if !admin {
		if e.Scope != "" || e.Nominees != nil || len(e.Append) > 0 || e.Take != nil || e.Access != "" || e.SiteOnly || e.Providers != nil || e.Capabilities != nil {
			return ErrDenied
		}
		if e.Listing == nil && len(e.Rules) == 0 {
			return invalid("未选择变更。")
		}
		if len(e.Rules) > 500 {
			return invalid("请分批保存定价。")
		}
		if e.Listing != nil && !*e.Listing && len(e.Rules) > 0 {
			return invalid("下架请单独提交，保留现有价格。")
		}
		return nil
	}
	if e.Listing != nil || e.ConfirmZero || len(e.Rules) > 0 {
		return ErrDenied
	}
	if _, err := parseTake(e.Take); err != nil {
		return err
	}
	if global {
		if e.Access != "" {
			return ErrDenied
		}
		if e.Scope != "" && !slices.Contains([]string{"all", "selected", "off"}, e.Scope) {
			return invalid("供货范围不正确。")
		}
		if e.Scope == "all" && r.Exclusive {
			return invalid("专属组仅允许定向分发。")
		}
		if e.Scope == "selected" && e.Nominees == nil || e.Nominees != nil && e.Scope != "selected" {
			return invalid("指定供货须明确提供完整名单。")
		}
		if e.SiteOnly && len(e.Append) == 0 && e.Nominees == nil {
			return invalid("子站特批仅适用于明确指定或追加的代理。")
		}
		if len(e.Append) > 0 && (e.Scope != "" || e.Nominees != nil || r.Scope == "off") {
			return invalid("请在供货中的分组单独追加代理。")
		}
		dest := e.Append
		if e.Nominees != nil {
			dest = *e.Nominees
		}
		for _, id := range dest {
			if !tenants[id] {
				return ErrMissing
			}
		}
		for _, list := range []*[]string{e.Providers, e.Capabilities} {
			if list == nil {
				continue
			}
			if len(*list) > 16 {
				return invalid("展示标签过多。")
			}
			for _, value := range *list {
				if strings.TrimSpace(value) == "" || len([]rune(value)) > 40 || list == e.Capabilities && !slices.Contains([]string{"text", "image", "video"}, value) {
					return invalid("展示分类不正确。")
				}
			}
		}
	} else {
		if e.Scope != "" || e.Nominees != nil || len(e.Append) > 0 || e.Providers != nil || e.Capabilities != nil {
			return ErrDenied
		}
		if !slices.Contains([]string{"", "append", "exclude", "inherit", "select", "withdraw"}, e.Access) || e.SiteOnly && e.Access != "append" {
			return invalid("请明确选择授权操作。")
		}
	}
	return nil
}
func mergeRules(old, patch []Rule, cards []Card) ([]Rule, error) {
	out := slices.Clone(old)
	seen := map[[3]string]bool{}
	for _, r := range patch {
		if err := r.validate(); err != nil {
			return nil, err
		}
		k := [3]string{r.Unit, r.Model, r.Spec}
		if seen[k] {
			return nil, invalid("同一报价不能重复提交。")
		}
		seen[k] = true
		idx := slices.IndexFunc(out, func(x Rule) bool { return x.Unit == r.Unit && x.Model == r.Model && x.Spec == r.Spec })
		if r.Kind == "clear" {
			if idx < 0 {
				return nil, ErrMissing
			}
			out = slices.Delete(out, idx, idx+1)
			continue
		}
		if !slices.ContainsFunc(cards, func(c Card) bool {
			return c.Issue == "" && c.Unit == r.Unit && (r.Model == "" || norm(c.Model) == r.Model) && (r.Spec == "" || norm(c.Spec) == r.Spec)
		}) {
			return nil, invalid("该分组没有匹配的可计费模型、规格或单位。")
		}
		if idx < 0 {
			out = append(out, r)
		} else {
			out[idx] = r
		}
	}
	sort.Slice(out, func(i, j int) bool { return fmt.Sprint(out[i]) < fmt.Sprint(out[j]) })
	return out, nil
}
func planRelation(v *relation, e CatalogEdit, mode string, admin, global bool, cards []Card) (Impact, error) {
	before := v.State
	after := before
	if mode != "" && before.Mode != mode {
		after.Mode = mode
		if mode == "selected" {
			after.Selected = before.Authorized
		}
	}
	if e.Scope != "" {
		after.Scope = e.Scope
	}
	if e.Nominees != nil {
		after.Nominated = slices.Contains(*e.Nominees, v.Tenant)
		if after.Nominated && !v.Main && !before.SiteOnly {
			if !e.SiteOnly && !before.Nominated {
				return Impact{}, conflict("指定名单包含主站受限的代理，请明确确认仅子站授权。")
			}
			if e.SiteOnly {
				after.SiteOnly = true
			}
		}
		if !after.Nominated {
			after.SiteOnly = false
		} else if !before.Nominated {
			after.Selected = true
			after.Excluded = false
		}
	}
	if slices.Contains(e.Append, v.Tenant) {
		e.Access = "append"
	}
	switch e.Access {
	case "append":
		if after.Scope == "off" {
			return Impact{}, conflict("该组已停止供货。")
		}
		if !v.Main && !e.SiteOnly && !before.SiteOnly {
			return Impact{}, conflict("超出店主主站权限，请明确勾选仅子站授权。")
		}
		after.Nominated = true
		after.Selected = true
		after.Excluded = false
		after.SiteOnly = before.SiteOnly || (e.SiteOnly && !v.Main)
	case "select":
		if after.Scope == "selected" && !after.Nominated || !v.Main && !after.SiteOnly || after.Scope == "off" {
			return Impact{}, conflict("该组未获定向授权，请用追加操作。")
		}
		after.Selected = true
		after.Excluded = false
	case "exclude":
		after.Excluded = true
		after.Selected = false
	case "withdraw":
		after.Nominated = false
		after.SiteOnly = false
		after.Selected = false
		after.Excluded = true
	case "inherit":
		after.Excluded = false
		after.Selected = false
	}
	if e.Take != nil {
		take, err := parseTake(e.Take)
		if err != nil {
			return Impact{}, err
		}
		if global {
			v.Global = take
		} else {
			v.Override = take
			v.LegacyOwner = false
		}
	}
	if !admin {
		if !before.Authorized {
			return Impact{}, ErrDenied
		}
		var err error
		after.Rules, err = mergeRules(before.Rules, e.Rules, cards)
		if err != nil {
			return Impact{}, err
		}
		if e.Listing != nil {
			after.Listed = *e.Listing
		}
	}
	after.refresh(*v)
	if e.Take != nil && !global && !after.Authorized && *e.Take != "" {
		return Impact{}, ErrDenied
	}
	valid, paused, zero := 0, 0, false
	for _, card := range cards {
		item := after.quote().Item(card)
		changed := false
		for _, r := range e.Rules {
			if r.Unit == card.Unit && (r.Model == "" || r.Model == norm(card.Model)) && (r.Spec == "" || r.Spec == norm(card.Spec)) {
				changed = true
			}
		}
		if item.Issue != "" {
			paused++
			if !admin && (changed || e.Listing != nil && *e.Listing) {
				return Impact{}, conflict(fmt.Sprintf("%s · %s %s · %s", v.Name, card.Model, card.Spec, item.Issue))
			}
			continue
		}
		valid++
		if item.Margin.IsZero() {
			zero = true
		}
	}
	if !admin && e.Listing != nil && *e.Listing {
		if valid == 0 {
			return Impact{}, ErrPrice
		}
		if zero && !e.ConfirmZero {
			return Impact{}, conflict("上架包含零差价的报价，请明确确认。")
		}
	}
	for _, rate := range v.Customers {
		if rate.LessThan(after.Take) {
			paused++
		}
	}
	count := len(before.Rules)
	if v.Price.Valid {
		count++
	}
	return Impact{Tenant: v.Tenant, Group: v.Group, Name: v.Name, Before: before, After: after, Keys: len(v.Keys), Customers: len(v.Customers), Tasks: v.Tasks, Prices: count, Paused: paused}, nil
}
