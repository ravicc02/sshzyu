package reseller

import "context"

// QuickListResult reports a one-click +20% listing run.
type QuickListResult struct {
	Listed  int `json:"listed"`
	Skipped int `json:"skipped"`
}

// QuickList lists every authorized, not-yet-listed group that has a usable
// price card at take+20% on each of its units. Percent rules apply to every
// unit (token/image/request/second): debit = take cost x 1.2, so fixed-price
// media groups get the same 20% margin without inventing a per-piece amount.
// Model-specific rules the owner already set are kept. Groups with a price
// issue or no callable model are skipped and counted, never half-listed.
// Already-listed groups are untouched, so re-running never reprices a shop.
func (s *Store) QuickList(ctx context.Context, actor, tid int64, operation string) (QuickListResult, error) {
	var out QuickListResult
	if actor <= 0 || tid <= 0 || ID(ctx) != 0 || !operationID.MatchString(operation) {
		return out, invalid("请提供有效的操作编号。")
	}
	edits := []CatalogEdit{}
	for page := 1; ; page++ {
		catalog, err := s.Catalog(ctx, tid, false, CatalogFilter{Page: page, Limit: 100})
		if err != nil {
			return out, err
		}
		for _, row := range catalog.Rows {
			if row.Listed || !row.Authorized {
				continue
			}
			if row.Issue != "" || row.Models == 0 || len(row.Units) == 0 {
				out.Skipped++
				continue
			}
			yes := true
			edit := CatalogEdit{Group: row.ID, Version: row.Version, Listing: &yes}
			for _, unit := range row.Units {
				edit.Rules = append(edit.Rules, Rule{Unit: unit, Kind: "percent", Value: "20"})
			}
			edits = append(edits, edit)
		}
		if page*100 >= catalog.Total {
			break
		}
	}
	if len(edits) == 0 {
		return out, nil
	}
	patch := CatalogPatch{Operation: operation, Reason: "一键上架全部有价分组（拿货价 +20%）", Edits: edits}
	preview, err := s.ChangeCatalog(ctx, actor, tid, false, false, patch)
	if err != nil {
		return out, err
	}
	patch.Preview = preview.Token
	if _, err = s.ChangeCatalog(ctx, actor, tid, false, true, patch); err != nil {
		return out, err
	}
	out.Listed = len(edits)
	return out, nil
}
