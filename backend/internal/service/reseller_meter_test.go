package service

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/reseller"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestStorefrontVideoMeters(t *testing.T) {
	d := decimal.RequireFromString
	for _, tc := range []struct {
		unit, base, kind, value, amount string
		quantity                        float64
	}{
		{reseller.Request, "1.50", "add", "0.30", "1.8", 1},
		{reseller.Second, "0.06", "add", "0.01", "0.56", 8},
		{reseller.Token, "1", "percent", "20", "0.24", 20000},
	} {
		price := d(tc.base)
		q := reseller.Quote{Take: d("1"), TaskKind: "video", TaskID: "t", Model: "m", Rules: []reseller.Rule{{Unit: tc.unit, Kind: tc.kind, Value: tc.value}}, Cards: []reseller.Card{{Unit: tc.unit, Model: "m", Base: &price, TokenPrices: map[string]decimal.Decimal{"output": d("10")}}}}
		result := &OpenAIForwardResult{VideoCount: 1, VideoDurationSeconds: 8}
		result.Usage.OutputTokens = 20000
		cost, err := frozenVideoCost(&q, result)
		require.NoError(t, err)
		require.Equal(t, tc.quantity, cost.Meter.Quantity)
		require.Equal(t, tc.unit, cost.Meter.Unit)
		require.Equal(t, d(tc.amount).InexactFloat64(), cost.ActualCost)
		result.VideoDurationSeconds = 0
		result.Usage.OutputTokens = 0
		if tc.unit != reseller.Request {
			_, err = frozenVideoCost(&q, result)
			require.ErrorIs(t, err, reseller.ErrMeter)
		}
	}
}
func TestStorefrontBatchPricePartialSuccess(t *testing.T) {
	d := decimal.RequireFromString
	price := d("0.08")
	q := reseller.Quote{Model: "img", Take: d("1"), Rules: []reseller.Rule{{Unit: reseller.Image, Kind: "add", Value: "0.02"}}, Cards: []reseller.Card{{Unit: reseller.Image, Model: "img", Spec: "2K", Base: &price}}}
	snapshot, err := tenantBatchPrice(q, "img", "2K", 5, 0.08, 1, 1, 12)
	require.NoError(t, err)
	require.Equal(t, 0.5, snapshot.HoldAmount)
	cost, err := BatchCharge(*snapshot.Quote, 3)
	require.NoError(t, err)
	require.Equal(t, "0.3", cost.Debit.String())
	require.Equal(t, "0.24", cost.Cost.String())
	none, err := BatchCharge(*snapshot.Quote, 0)
	require.NoError(t, err)
	require.True(t, none.Debit.IsZero())
}
