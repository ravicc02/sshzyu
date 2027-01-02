package reseller

import (
	"encoding/json"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestCatalogPriceUnitsAndWalletRounding(t *testing.T) {
	d := decimal.RequireFromString
	for _, tc := range []struct{ unit, kind, value, base, qty, take, cost, debit, margin string }{
		{Token, "percent", "25", "1", "1", "0.12", "0.12", "0.15", "0.03"},
		{Token, "percent", "25", "1", "1", "0.16", "0.16", "0.2", "0.04"},
		{Image, "add", "0.02", "0.24", "3", "1", "0.24", "0.3", "0.06"},
		{Request, "add", "0.3", "1.50", "1", "1", "1.5", "1.8", "0.3"},
		{Second, "add", "0.01", "0.48", "8", "1", "0.48", "0.56", "0.08"},
		{Token, "percent", "20", "0.2", "20000", "1", "0.2", "0.24", "0.04"},
		{Image, "fixed", "0.000000008", "0.000000005", "1", "1", "0.00000001", "0.00000001", "0"},
	} {
		q := Quote{Take: d(tc.take), Retail: d(tc.take), Rules: []Rule{{Unit: tc.unit, Kind: tc.kind, Value: tc.value}}}
		charge, err := q.Calculate([]Line{{Unit: tc.unit, Model: "m", Quantity: d(tc.qty), Base: d(tc.base)}})
		require.NoError(t, err)
		require.Equal(t, tc.cost, charge.Cost.String())
		require.Equal(t, tc.debit, charge.Debit.String())
		require.Equal(t, tc.margin, charge.Margin.String())
		if tc.unit != Token {
			require.Nil(t, charge.Multiplier)
		}
		if tc.unit == Image && tc.kind == "add" {
			require.Equal(t, "0.2", charge.Debit.Sub(grantConsumed(charge.Debit, d("0.1"))).String())
		}
	}
}
func TestCatalogPricePrecedenceAndFrozenTask(t *testing.T) {
	d := decimal.RequireFromString
	q := Quote{TenantID: 1, CustomerID: 2, KeyID: 4, GroupID: 6, Take: d("1"), Legacy: d("1.5"), Rules: []Rule{
		{Unit: Image, Kind: "percent", Value: "10"}, {Unit: Image, Model: "img", Spec: "2k", Kind: "add", Value: "0.02"},
		{Unit: Request, Kind: "add", Value: "0.3"},
	}}
	lines := []Line{{Unit: Image, Model: "IMG", Spec: "2K", Quantity: d("3"), Base: d("0.24")}, {Unit: Request, Model: "call", Quantity: d("1"), Base: d("1.5")}}
	c, err := q.Calculate(lines)
	require.NoError(t, err)
	require.Equal(t, "2.1", c.Debit.String())
	require.Equal(t, "mixed", c.Unit)
	require.Nil(t, c.Multiplier)
	override := d("1.1")
	q.CustomerRate = &override
	c, err = q.Calculate(lines[:1])
	require.NoError(t, err)
	require.Equal(t, "0.264", c.Debit.String())
	q.CustomerRate = nil
	q.Version = "frozen"
	q.TaskKind = "image"
	q.TaskID = "task"
	price := d("0.08")
	q.Cards = []Card{{Model: "img", Spec: "2K", Unit: Image, Base: &price}}
	data, err := json.Marshal(q)
	require.NoError(t, err)
	q.Rules[1].Value = "0.99"
	q.Take = d("2")
	var restored Quote
	require.NoError(t, json.Unmarshal(data, &restored))
	l, err := restored.FrozenLine("img", Image, "2k", 3)
	require.NoError(t, err)
	restored.Lines = []Line{l}
	c, err = restored.Charge(0.24, "img")
	require.NoError(t, err)
	require.Equal(t, "0.3", c.Debit.String())
	require.Error(t, restored.ValidateBinding(1, 2, 4, 5))
	require.Error(t, restored.ValidateBinding(3, 2, 4, 6))
	require.Error(t, restored.ValidateBinding(1, 2, 3, 6))
	_, err = restored.FrozenLine("img", Second, "2k", 3)
	require.ErrorIs(t, err, ErrMeter)
	_, err = restored.FrozenLine("img", Image, "2k", 0)
	require.ErrorIs(t, err, ErrMeter)
	_, err = restored.Charge(0.25, "img")
	require.ErrorIs(t, err, ErrMeter)
	q = Quote{Take: d("0.16"), Legacy: d("0.15")}
	_, err = q.Calculate([]Line{{Unit: Token, Model: "m", Base: d("1"), Quantity: d("1")}})
	require.ErrorIs(t, err, ErrFloor)
}
func TestCatalogExplicitGrantAndConsent(t *testing.T) {
	d := decimal.RequireFromString
	r := relation{Tenant: 1, Group: 2, Exclusive: true, Default: d("1"), State: grantState{Scope: "selected", Mode: "inherit"}}
	_, err := planRelation(&r, CatalogEdit{Access: "select"}, "", true, false, nil)
	require.Error(t, err)
	_, err = planRelation(&r, CatalogEdit{Access: "append"}, "", true, false, nil)
	require.Error(t, err)
	i, err := planRelation(&r, CatalogEdit{Access: "append", SiteOnly: true}, "", true, false, nil)
	require.NoError(t, err)
	require.True(t, i.After.Authorized)
	require.False(t, i.After.Listed)
	r.State = i.After
	r.State.Listed = true
	i, err = planRelation(&r, CatalogEdit{Access: "withdraw"}, "", true, false, nil)
	require.NoError(t, err)
	require.False(t, i.After.Authorized)
	require.False(t, i.After.Listed)
	r.State = i.After
	i, err = planRelation(&r, CatalogEdit{Access: "inherit"}, "", true, false, nil)
	require.NoError(t, err)
	require.False(t, i.After.Authorized)
	require.ErrorIs(t, validateEdit(CatalogEdit{Group: 1, Version: "v", Access: "append"}, false, false, CatalogRow{}, nil), ErrDenied)
	require.Error(t, validateEdit(CatalogEdit{Group: 1, Version: "v", Scope: "all"}, true, true, CatalogRow{Exclusive: true}, nil))
	require.Error(t, Rule{Unit: Token, Kind: "fixed", Value: "0.1"}.validate())
	require.Error(t, Rule{Unit: Second, Kind: "multiplier", Value: "1"}.validate())
}

func TestCatalogInlinePriceAndUnlist(t *testing.T) {
	base := decimal.RequireFromString("0.08")
	r := relation{Tenant: 1, Group: 2, Main: true, Default: decimal.NewFromInt(1), State: grantState{Mode: "inherit", Scope: "all", Authorized: true, Listed: true}}
	listed := false
	card := Card{Unit: Image, Model: "m", Spec: "2K", Base: &base}
	e := CatalogEdit{Group: 2, Version: "v", Listing: &listed, Rules: []Rule{{Model: "m", Unit: Image, Spec: "2k", Kind: "add", Value: "0.02"}}}
	require.NoError(t, validateEdit(e, false, false, CatalogRow{}, nil))
	result, err := planRelation(&r, e, "", false, false, []Card{card})
	require.NoError(t, err)
	require.False(t, result.After.Listed)
	require.Equal(t, "0.1", result.After.quote().Item(card).Price.String())
	require.Zero(t, result.ZeroMargin)
	e.Rules = nil
	listed = true
	result, err = planRelation(&r, e, "", false, false, []Card{card})
	require.NoError(t, err)
	require.Equal(t, 1, result.ZeroMargin)
	e.Rules = []Rule{{Model: "m", Unit: Image, Spec: "2k", Kind: "fixed", Value: "0.01"}}
	_, err = planRelation(&r, e, "", false, false, []Card{card})
	require.Error(t, err)
}
