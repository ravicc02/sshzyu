package service

import (
	"github.com/Wei-Shaw/sub2api/internal/reseller"
	"github.com/shopspring/decimal"
	"strings"
)

// Batch provider rates account for the existing batch discount before applying
// storefront prices. The upstream account multiplier is solely for statistics.
func tenantBatchPrice(q reseller.Quote, model, size string, n int, unit, discount, hold, account float64) (*BatchImagePricingSnapshot, error) {
	if n < 1 || !validCost(unit) || !validCost(discount) || hold < discount || q.Model != "" && !strings.EqualFold(q.Model, model) {
		return nil, ErrBatchImageSettlementPricingMissing
	}
	card, err := q.CardFor(model, reseller.Image, size)
	if err != nil {
		return nil, ErrBatchImageSettlementPricingMissing
	}
	base := decimal.NewFromFloat(unit).Mul(decimal.NewFromFloat(discount)).Round(10)
	card.Spec = size
	card.Base = &base
	card.Source = "batch_image"
	q.Model = card.Model
	q.Cards = []reseller.Card{card}
	q.Version = reseller.Digest([]any{q.Version, card})
	item := q.Item(card)
	if item.Price == nil || !item.Price.IsPositive() {
		return nil, ErrBatchImageSettlementPricingMissing
	}
	cost, err := BatchCharge(q, n)
	if err != nil {
		return nil, err
	}
	held := cost.Debit.Mul(decimal.NewFromFloat(hold)).Div(decimal.NewFromFloat(discount)).RoundCeil(8)
	return &BatchImagePricingSnapshot{Quote: &q, BaseUnitPrice: unit, GroupRateMultiplier: q.Take.InexactFloat64(), GroupRateMultiplierWithoutModel: q.Take.InexactFloat64(), AccountRateMultiplier: account, BatchDiscountMultiplier: discount, HoldMultiplier: hold, BillableUnitPrice: item.Price.Round(10).InexactFloat64(), HoldUnitPrice: held.Div(decimal.NewFromInt(int64(n))).RoundCeil(10).InexactFloat64(), EstimatedCost: cost.Debit.InexactFloat64(), HoldAmount: held.InexactFloat64()}, nil
}
func BatchCharge(q reseller.Quote, n int) (reseller.Charge, error) {
	if n == 0 {
		return reseller.Charge{}, nil
	}
	if len(q.Cards) != 1 || q.Cards[0].Unit != reseller.Image {
		return reseller.Charge{}, reseller.ErrMeter
	}
	l, err := q.FrozenLine(q.Model, reseller.Image, q.Cards[0].Spec, n)
	if err != nil {
		return reseller.Charge{}, err
	}
	return q.Calculate([]reseller.Line{l})
}
