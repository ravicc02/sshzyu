package service

import (
	"context"
	"math"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/reseller"
	"github.com/shopspring/decimal"
)

// CostMeter is set at the point at which the gateway chooses a price. In
// particular, CostBreakdown.BillingMode may be "video" for a per-call fee.
type CostMeter struct {
	Unit, Model, Spec, Source string
	Quantity                  float64
	Total                     float64
	Missing                   bool
}

func (c *CostBreakdown) addSurcharge(m CostMeter, amount float64) {
	m.Total = amount
	c.Surcharges = append(c.Surcharges, m)
}
func frozenVideoCost(q *reseller.Quote, result *OpenAIForwardResult) (*CostBreakdown, error) {
	if q == nil || result == nil || q.TaskKind != "video" || len(q.Cards) == 0 {
		return nil, reseller.ErrMeter
	}
	model := q.Model
	spec := result.VideoResolution
	if q.Cards[0].Unit == reseller.Token {
		spec = ""
		for _, c := range q.Cards {
			if IsVideoTokenPriceTier(c.Spec) {
				spec = VideoTokenPriceNoReference
				if result.HasReferenceVideo {
					spec = VideoTokenPriceWithReference
				}
				break
			}
		}
	}
	card, err := q.CardFor(model, "", spec)
	if err != nil {
		return nil, err
	}
	count := result.VideoCount
	mode := BillingModeVideo
	switch card.Unit {
	case reseller.Token:
		count = result.Usage.OutputTokens
		mode = BillingModeToken
	case reseller.Second:
		if result.VideoDurationSeconds <= 0 || result.VideoCount <= 0 {
			return nil, reseller.ErrMeter
		}
		count = NormalizeVideoBillingDurationSecondsForModel(model, result.VideoDurationSeconds) * result.VideoCount
	case reseller.Request:
	default:
		return nil, reseller.ErrMeter
	}
	l, err := q.FrozenLine(model, card.Unit, spec, count)
	if err != nil {
		return nil, err
	}
	charge, err := q.Calculate([]reseller.Line{l})
	if err != nil {
		return nil, err
	}
	cost := &CostBreakdown{TotalCost: charge.Base.InexactFloat64(), ActualCost: charge.Debit.InexactFloat64(), BillingMode: string(mode), Meter: CostMeter{Model: l.Model, Unit: l.Unit, Spec: l.Spec, Quantity: l.Quantity.InexactFloat64(), Source: l.Source}}
	if mode == BillingModeToken {
		cost.OutputCost = cost.TotalCost
	}
	return cost, nil
}
func priceTenantUsage(log *UsageLog, p *postUsageBillingParams) error {
	key := p.APIKey
	q := *key.ResellerQuote
	c := p.Cost
	if key.GroupID == nil || log.GroupID == nil || *key.GroupID != *log.GroupID || log.APIKeyID != key.ID || log.UserID != p.User.ID || q.ValidateBinding(p.User.TenantID, p.User.ID, key.ID, *key.GroupID) != nil {
		return reseller.ErrDenied
	}
	if c.Meter.Missing || !validCost(c.TotalCost) {
		return reseller.ErrMeter
	}
	base := decimal.NewFromFloat(c.TotalCost).Round(10)
	lines := []reseller.Line{}
	for _, m := range c.Surcharges {
		if !validCost(m.Total) || m.Quantity <= 0 {
			return reseller.ErrMeter
		}
		v := decimal.NewFromFloat(m.Total).Round(10)
		lines = append(lines, reseller.Line{Unit: m.Unit, Model: m.Model, Spec: m.Spec, Quantity: decimal.NewFromFloat(m.Quantity), Source: m.Source, Base: v})
		base = base.Sub(v)
	}
	m := c.Meter
	if m.Unit == "" {
		if c.BillingMode != "" && c.BillingMode != string(BillingModeToken) {
			return reseller.ErrMeter
		}
		m.Unit = reseller.Token
		m.Quantity = float64(log.TotalTokens() + log.ImageInputTokens + log.ImageOutputTokens)
	}
	if m.Unit == reseller.Token && m.Quantity == 0 {
		m.Quantity = float64(log.TotalTokens() + log.ImageInputTokens + log.ImageOutputTokens)
	}
	if base.IsPositive() || len(lines) == 0 {
		if !validCost(m.Quantity) || m.Quantity <= 0 {
			return reseller.ErrMeter
		}
		model := firstNonEmpty(m.Model, q.Model, log.Model)
		if m.Source != "search" && m.Source != "web_search" && m.Unit != "other" {
			card, err := q.CardFor(model, m.Unit, m.Spec)
			if err != nil {
				return err
			}
			model = card.Model
			if q.TaskKind == "image" && m.Unit != reseller.Token {
				base = card.Base.Mul(decimal.NewFromFloat(m.Quantity)).Round(10)
			}
			if base.IsZero() && card.Base.IsPositive() {
				return reseller.ErrMeter
			}
			if m.Source == "" {
				m.Source = card.Source
			}
		}
		lines = append([]reseller.Line{{Unit: m.Unit, Model: model, Spec: m.Spec, Source: m.Source, Quantity: decimal.NewFromFloat(m.Quantity), Base: base}}, lines...)
	}
	q.Lines = lines
	charge, err := q.Calculate(lines)
	if err != nil {
		return err
	}
	// Avoid mutating authentication/WS snapshots. Every command owns its meter.
	clone := *key
	clone.ResellerQuote = &q
	p.APIKey = &clone
	c.TotalCost = charge.Base.InexactFloat64()
	log.TotalCost = c.TotalCost
	c.ActualCost = charge.Debit.InexactFloat64()
	log.ActualCost = c.ActualCost
	log.UnitPriced = charge.Multiplier == nil
	log.RateMultiplierWithoutModel = nil
	if charge.Multiplier != nil {
		display := charge.Multiplier.InexactFloat64()
		log.RateMultiplier = display
		log.RateMultiplierWithoutModel = &display
	}
	return nil
}
func (d inflightEstimateDeps) estimateTenant(ctx context.Context, key *APIKey, req InflightEstimateRequest) (float64, bool) {
	q := key.ResellerQuote
	if q == nil {
		return 0, false
	}
	if q.TaskKind == "video" || req.Model == "" {
		return 0, true
	}
	best := -1.0
	spec := reseller.RequestSpec(ctx)
	units := max(1, req.Units)
	for _, card := range q.Cards {
		if q.Model == "" && !strings.EqualFold(card.Model, req.Model) && !strings.EqualFold(card.Alias, req.Model) {
			continue
		}
		if card.Issue != "" || card.Base == nil || spec != "" && card.Spec != "" && !strings.EqualFold(spec, card.Spec) {
			continue
		}
		count := units
		var base decimal.Decimal
		switch card.Unit {
		case reseller.Token:
			copyReq := req
			copyReq.Kind = InflightEstimateToken
			copyReq.SearchCalls = 0
			value := d.estimateForContext(ctx, key, copyReq, 1, 1, key.Group != nil && key.Group.Platform == PlatformComposite)
			if card.Capability == "video" {
				_, n := tokenCounts(inflightReservationCfg(d.cfg), req.BodyBytes, req.MaxTokens)
				value = card.TokenPrices["output"].Mul(decimal.NewFromInt(int64(n))).Shift(-6).InexactFloat64()
			}
			if !validCost(value) || value <= 0 {
				continue
			}
			base = decimal.NewFromFloat(value)
			count = 1
		case reseller.Second:
			count = satMulInt(units, NormalizeVideoBillingDurationSecondsForModel(card.Model, req.VideoDurationSeconds))
			base = card.Base.Mul(decimal.NewFromInt(int64(count)))
		case reseller.Request, reseller.Image:
			base = card.Base.Mul(decimal.NewFromInt(int64(count)))
		default:
			continue
		}
		lines := []reseller.Line{{Unit: card.Unit, Model: card.Model, Spec: card.Spec, Base: base, Quantity: decimal.NewFromInt(int64(count))}}
		if req.SearchCalls > 0 && d.billing != nil {
			search := d.billing.CalculateSearchCost(req.SearchCalls, groupSearchPricePer1kFromAPIKey(key), 1)
			if search.TotalCost > 0 {
				lines = append(lines, reseller.Line{Unit: reseller.Request, Model: "search", Base: decimal.NewFromFloat(search.TotalCost), Quantity: decimal.NewFromInt(int64(req.SearchCalls))})
			}
		}
		charge, err := q.Calculate(lines)
		if err == nil {
			best = math.Max(best, charge.Debit.InexactFloat64())
		}
	}
	if best < 0 {
		return 0, false
	}
	return best, true
}
