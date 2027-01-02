package reseller

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/shopspring/decimal"
)

// Catalog writes, openings and legacy writes acquire the same transaction lock
// before tenant locks. The preview is side-effect free, including sequences.
func lockCatalog(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(742179,279)`)
	return err
}
func event(ctx context.Context, tx *sql.Tx, actor, tid, gid int64, action, reason, operation string, before, after any) error {
	b, err := json.Marshal(before)
	if err != nil {
		return err
	}
	a, err := json.Marshal(after)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO reseller_pricing_events(tenant_id,group_id,actor_id,action,reason,before_value,after_value,operation_id) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, Ref(tid), Ref(gid), actor, action, reason, string(b), string(a), operation)
	return err
}
func notice(ctx context.Context, tx *sql.Tx, owner, actor int64, title, content string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO announcements(title,content,status,notify_mode,targeting,created_by,updated_by,created_at,updated_at)
 VALUES($1,$2,'active','popup',jsonb_build_object('recipient_id',$3::bigint),$4,$4,now(),now())`, title, content, owner, actor)
	return err
}
func (s *Store) ChangeCatalog(ctx context.Context, actor, tid int64, admin, save bool, patch CatalogPatch) (ChangePreview, error) {
	out := ChangePreview{Changes: []Impact{}}
	global := tid == 0
	if actor <= 0 || tid < 0 || ID(ctx) != 0 || !admin && (global || patch.Mode != "") {
		return out, ErrDenied
	}
	if len(patch.Edits) > 250 || len(patch.Edits) == 0 && patch.Mode == "" || !operationID.MatchString(patch.Operation) || len([]rune(patch.Reason)) > 300 || admin && strings.TrimSpace(patch.Reason) == "" {
		return out, invalid("请提供操作编号、变更内容和操作原因。")
	}
	if patch.Mode != "" && (global || patch.Mode != "selected" && patch.Mode != "inherit") {
		return out, invalid("分配模式不正确。")
	}
	fingerprint := Digest([]any{actor, tid, admin, patch})
	if fingerprint == "" {
		return out, ErrPrice
	}
	// A final save re-reads the cards; never trust client-provided costs.
	err := transaction(ctx, s.DB, func(tx *sql.Tx) error {
		if save {
			if err := lockCatalog(ctx, tx); err != nil {
				return err
			}
		}
		var ok bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users u WHERE u.id=$1 AND u.status='active' AND u.tenant_id IS NULL AND u.deleted_at IS NULL AND
    (CASE WHEN $2::boolean THEN u.role='admin' ELSE EXISTS(SELECT 1 FROM reseller_tenants t WHERE t.id=$3 AND t.owner_id=u.id AND t.status<>'sealed') END))`, actor, admin, tid).Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return ErrDenied
		}
		if save {
			var old string
			var raw []byte
			err := tx.QueryRowContext(ctx, `SELECT fingerprint,result FROM reseller_catalog_operations WHERE actor_id=$1 AND operation_id=$2`, actor, patch.Operation).Scan(&old, &raw)
			if err == nil {
				if old != fingerprint {
					return conflict("该操作编号已用于其他变更。")
				}
				return json.Unmarshal(raw, &out)
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}
		tenants := map[int64]bool{}
		stmt := `SELECT id FROM reseller_tenants WHERE ($1::bigint=0 OR id=$1) ORDER BY id`
		if save {
			stmt += " FOR UPDATE"
		}
		rows, err := tx.QueryContext(ctx, stmt, tid)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id int64
			if err = rows.Scan(&id); err != nil {
				rows.Close()
				return err
			}
			tenants[id] = true
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			return err
		}
		if !global && !tenants[tid] {
			return ErrMissing
		}
		mode, version, err := catalogMode(ctx, tx, tid)
		if err != nil {
			return err
		}
		if patch.Mode != "" && patch.ModeVersion != version {
			return conflict("分配模式已变化，请重新读取。")
		}
		edits := map[int64]CatalogEdit{}
		ids := []int64{}
		amountUnit := ""
		for _, e := range patch.Edits {
			if e.Group <= 0 || edits[e.Group].Group != 0 {
				return invalid("分组无效或重复。")
			}
			edits[e.Group] = e
			ids = append(ids, e.Group)
			for _, rule := range e.Rules {
				if (rule.Kind == "fixed" || rule.Kind == "add") && rule.Model == "" {
					if amountUnit != "" && amountUnit != rule.Unit {
						return invalid("固定金额不能跨单位批量设置。")
					}
					amountUnit = rule.Unit
				}
			}
		}
		if patch.Mode != "" {
			ids = nil
		}
		if save {
			// Share-lock live pricing sources against simultaneous administrative edits.
			raw, _ := json.Marshal(ids)
			if _, err = tx.ExecContext(ctx, `SELECT id FROM groups WHERE ($1::jsonb='null' OR $1::jsonb @> jsonb_build_array(id)) ORDER BY id FOR SHARE`, string(raw)); err != nil {
				return err
			}
		}
		directory, err := catalogRows(ctx, tx, tid, admin, ids)
		if err != nil {
			return err
		}
		cards, err := s.panelCards(ctx, directory)
		if err != nil {
			return err
		}
		ids = []int64{}
		byID := map[int64]CatalogRow{}
		for _, r := range directory {
			ids = append(ids, r.ID)
			r.Version = Digest([]any{r, cards[r.ID]})
			byID[r.ID] = r
			if e, has := edits[r.ID]; has {
				if e.Version != r.Version {
					return conflictGroup(r.ID)
				}
				if err = validateEdit(e, admin, global, r, tenants); err != nil {
					return err
				}
			}
		}
		for id := range edits {
			if _, ok := byID[id]; !ok {
				return conflictGroup(id)
			}
		}
		pairs, err := relations(ctx, tx, tid, ids)
		if err != nil {
			return err
		}
		keys := map[int64]bool{}
		owners := map[int64]int64{}
		keySets := [][]int64{}
		for i := range pairs {
			v := &pairs[i]
			e := edits[v.Group]
			impact, err := planRelation(v, e, patch.Mode, admin, global, cards[v.Group])
			if err != nil {
				return err
			}
			if admin && Digest(impact.Before) == Digest(impact.After) {
				continue
			}
			if !impact.Before.Authorized && impact.After.Authorized {
				out.Added++
			}
			if impact.Before.Authorized && !impact.After.Authorized {
				out.Withdrawn++
			}
			if impact.Before.Listed {
				out.Listed++
			}
			for _, id := range v.Keys {
				keys[id] = true
			}
			keySets = append(keySets, v.Keys)
			owners[v.Tenant] = v.Owner
			out.Customers += impact.Customers
			out.Prices += impact.Prices
			out.Tasks += impact.Tasks
			out.Paused += impact.Paused
			out.Changes = append(out.Changes, impact)
		}
		out.Keys = len(keys)
		snapshot := patch
		snapshot.Preview = ""
		out.Token = Digest([]any{actor, tid, admin, snapshot, out, keySets, byID})
		if !save {
			return nil
		}
		if patch.Preview == "" || patch.Preview != out.Token {
			return conflict("授权、报价或影响范围已变化，请重新预览。")
		}
		if global {
			for _, e := range patch.Edits {
				if err = saveGlobal(ctx, tx, actor, patch, e, byID[e.Group]); err != nil {
					return err
				}
			}
		} else if patch.Mode != "" && patch.Mode != mode {
			if _, err = tx.ExecContext(ctx, `UPDATE reseller_tenants SET allocation_mode=$2 WHERE id=$1`, tid, patch.Mode); err != nil {
				return err
			}
			if err = event(ctx, tx, actor, tid, 0, "mode", patch.Reason, patch.Operation, mode, patch.Mode); err != nil {
				return err
			}
		}
		notices := map[int64][]string{}
		for _, imp := range out.Changes {
			e := edits[imp.Group]
			action := "pricing"
			if admin {
				action = "distribution"
				if err = saveGrant(ctx, tx, imp, e, global); err != nil {
					return err
				}
				if imp.Before.Authorized && !imp.After.Authorized {
					action = "withdraw"
				} else if imp.After.Authorized && !imp.Before.Authorized {
					action = "grant"
				}
				if !imp.Before.Take.Equal(imp.After.Take) {
					if _, err = tx.ExecContext(ctx, `INSERT INTO reseller_rate_changes(tenant_id,group_id,actor_id,old_rate,new_rate) VALUES($1,$2,$3,$4,$5)`, imp.Tenant, imp.Group, actor, imp.Before.Take, imp.After.Take); err != nil {
						return err
					}
				}
				if imp.Before.Authorized || imp.After.Authorized {
					state := "已撤回"
					if imp.After.Authorized {
						state = "待上架"
						if imp.After.Listed {
							state = "已上架"
						}
					}
					notices[imp.Tenant] = append(notices[imp.Tenant], fmt.Sprintf("%s · %s · 拿货 %s× · 需处理 %d 项", imp.Name, state, imp.After.Take, imp.Paused))
				}
			} else {
				if err = saveListing(ctx, tx, tid, e); err != nil {
					return err
				}
				if e.Listing != nil {
					action = "unlist"
					if *e.Listing {
						action = "list"
					}
				}
			}
			if err = event(ctx, tx, actor, imp.Tenant, imp.Group, action, patch.Reason, patch.Operation, imp.Before, imp.After); err != nil {
				return err
			}
		}
		for id, lines := range notices {
			if err = notice(ctx, tx, owners[id], actor, "分组供货或拿货价已调整", strings.Join(lines, "\n")+"\n"+patch.Reason); err != nil {
				return err
			}
		}
		raw, err := json.Marshal(out)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO reseller_catalog_operations(actor_id,operation_id,fingerprint,result) VALUES($1,$2,$3,$4)`, actor, patch.Operation, fingerprint, string(raw))
		return err
	})
	return out, err
}
func saveGlobal(ctx context.Context, tx *sql.Tx, actor int64, p CatalogPatch, e CatalogEdit, r CatalogRow) error {
	scope := r.Scope
	if e.Scope != "" {
		scope = e.Scope
	}
	take, _ := parseTake(e.Take)
	providers, capabilities := r.Providers, r.Capabilities
	if e.Providers != nil {
		providers = *e.Providers
	}
	if e.Capabilities != nil {
		capabilities = *e.Capabilities
	}
	if providers == nil {
		providers = []string{}
	}
	if capabilities == nil {
		capabilities = []string{}
	}
	a, _ := json.Marshal(providers)
	b, _ := json.Marshal(capabilities)
	if _, err := tx.ExecContext(ctx, `INSERT INTO reseller_catalog_groups(group_id,scope,take,providers,capabilities) VALUES($1,$2,$3,
  ARRAY(SELECT jsonb_array_elements_text($4::jsonb)),ARRAY(SELECT jsonb_array_elements_text($5::jsonb)))
  ON CONFLICT(group_id) DO UPDATE SET scope=excluded.scope,take=CASE WHEN $6 THEN excluded.take ELSE reseller_catalog_groups.take END,
  providers=excluded.providers,capabilities=excluded.capabilities,updated_at=now()`, e.Group, scope, take, string(a), string(b), e.Take != nil); err != nil {
		return err
	}
	return event(ctx, tx, actor, 0, e.Group, "catalog", p.Reason, p.Operation, r, e)
}
func saveGrant(ctx context.Context, tx *sql.Tx, i Impact, e CatalogEdit, global bool) error {
	a := i.After
	// An exclusive group has a virtual 'selected' scope until its first explicit
	// nomination. Materialize only this policy, never the main-site grant.
	if !global && e.Access == "append" && a.Scope == "selected" {
		if _, err := tx.ExecContext(ctx, `INSERT INTO reseller_catalog_groups(group_id,scope) SELECT id,'selected' FROM groups WHERE id=$1 AND is_exclusive AND status='active' AND deleted_at IS NULL AND subscription_type='standard' ON CONFLICT(group_id) DO NOTHING`, i.Group); err != nil {
			return err
		}
	}
	take, _ := parseTake(e.Take)
	if _, err := tx.ExecContext(ctx, `INSERT INTO reseller_group_grants(tenant_id,group_id,nominated,selected,excluded,site_only,take)
 VALUES($1,$2,$3,$4,$5,$6,CASE WHEN $8 THEN $7::numeric ELSE NULL END) ON CONFLICT(tenant_id,group_id) DO UPDATE SET
 nominated=excluded.nominated,selected=excluded.selected,excluded=excluded.excluded,site_only=excluded.site_only,
 take=CASE WHEN $8 THEN excluded.take ELSE reseller_group_grants.take END,
 legacy_owner_rate=CASE WHEN $8 THEN false ELSE reseller_group_grants.legacy_owner_rate END`, i.Tenant, i.Group, a.Nominated, a.Selected, a.Excluded, a.SiteOnly, take, e.Take != nil && !global); err != nil {
		return err
	}
	var effective bool
	if err := tx.QueryRowContext(ctx, `SELECT authorized FROM reseller_group_access WHERE tenant_id=$1 AND group_id=$2`, i.Tenant, i.Group).Scan(&effective); err != nil {
		return err
	}
	if effective != a.Authorized {
		return conflictGroup(i.Group)
	}
	if i.Before.Authorized && !a.Authorized {
		_, err := tx.ExecContext(ctx, `SELECT reseller_invalidate_listing($1,$2)`, i.Tenant, i.Group)
		return err
	}
	return nil
}
func saveListing(ctx context.Context, tx *sql.Tx, tid int64, e CatalogEdit) error {
	for _, r := range e.Rules {
		if r.Kind == "clear" {
			if _, err := tx.ExecContext(ctx, `DELETE FROM reseller_price_rules WHERE tenant_id=$1 AND group_id=$2 AND unit=$3 AND model=$4 AND spec=$5`, tid, e.Group, r.Unit, r.Model, r.Spec); err != nil {
				return err
			}
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO reseller_price_rules(tenant_id,group_id,unit,model,spec,kind,value) VALUES($1,$2,$3,$4,$5,$6,$7)
   ON CONFLICT(tenant_id,group_id,unit,model,spec) DO UPDATE SET kind=excluded.kind,value=excluded.value,updated_at=now()`, tid, e.Group, r.Unit, r.Model, r.Spec, r.Kind, r.Value); err != nil {
			return err
		}
	}
	if e.Listing != nil {
		res, err := tx.ExecContext(ctx, `INSERT INTO reseller_group_listings(tenant_id,group_id,state,confirmed_generation)
 SELECT tenant_id,group_id,CASE WHEN $3 THEN 'listed' ELSE 'unlisted' END,CASE WHEN $3 THEN generation END FROM reseller_editable_rates WHERE tenant_id=$1 AND group_id=$2
 ON CONFLICT(tenant_id,group_id) DO UPDATE SET state=excluded.state,confirmed_generation=excluded.confirmed_generation,updated_at=now()`, tid, e.Group, *e.Listing)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return ErrDenied
		}
	}
	return nil
}

// Trial and panel previews use the same decimal calculator as settlement.
func (q Quote) trial(c Card, t Trial) (Row, error) {
	if c.Issue != "" || c.Base == nil {
		return nil, ErrMeter
	}
	qty := decimal.NewFromInt(t.Quantity)
	base := c.Base.Mul(qty)
	if c.Unit == Token {
		value, ok := c.TokenPrices[t.Component]
		if !ok {
			return nil, ErrMeter
		}
		base = value.Mul(qty).Shift(-6)
	}
	charge, err := q.Calculate([]Line{{Unit: c.Unit, Model: c.Model, Spec: c.Spec, Quantity: qty, Base: base}})
	if err != nil {
		return nil, err
	}
	return Row{"quantity": qty, "unit": c.Unit, "base": charge.Base, "cost": charge.Cost, "debit": charge.Debit, "margin": charge.Margin, "rate": charge.Multiplier}, nil
}

type Trial struct {
	Group     int64  `json:"group"`
	Model     string `json:"model"`
	Unit      string `json:"unit"`
	Spec      string `json:"spec"`
	Quantity  int64  `json:"quantity"`
	Component string `json:"component"`
	Rules     []Rule `json:"rules"`
}

func (s *Store) Trial(ctx context.Context, tid int64, admin bool, t Trial) (Row, error) {
	if t.Group <= 0 || t.Quantity < 1 || t.Quantity > 1000000000 {
		return nil, ErrMeter
	}
	page, err := s.Catalog(ctx, tid, admin, CatalogFilter{Group: t.Group})
	if err != nil {
		return nil, err
	}
	r := page.Rows[0]
	cards := make([]Card, 0, len(r.Items))
	for _, i := range r.Items {
		cards = append(cards, i.Card)
	}
	idx := slices.IndexFunc(cards, func(c Card) bool {
		return norm(c.Model) == norm(t.Model) && c.Unit == t.Unit && norm(c.Spec) == norm(t.Spec)
	})
	if idx < 0 {
		return nil, ErrMeter
	}
	q := r.quote()
	q.Rules, err = mergeRules(q.Rules, t.Rules, cards)
	if err != nil {
		return nil, err
	}
	return q.trial(cards[idx], t)
}
