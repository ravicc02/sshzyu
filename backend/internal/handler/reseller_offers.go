package handler

import (
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/reseller"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func retailGroup(g *dto.Group, rate float64, items []reseller.SaleItem) *dto.Group {
	if g == nil {
		return nil
	}
	return &dto.Group{ID: g.ID, Name: g.Name, Description: g.Description, Platform: g.Platform, Status: g.Status, IsExclusive: g.IsExclusive, SubscriptionType: g.SubscriptionType,
		RateMultiplier: rate, SaleItems: items, AllowImageGeneration: g.AllowImageGeneration, AllowBatchImageGeneration: g.AllowBatchImageGeneration,
		AllowMessagesDispatch: g.AllowMessagesDispatch, AllowLive: g.AllowLive, ClaudeCodeOnly: g.ClaudeCodeOnly, RPMLimit: g.RPMLimit, LongContextPricingEnabled: g.LongContextPricingEnabled}
}
func saleForModel(items []reseller.SaleItem, name string) []reseller.SaleItem {
	var out []reseller.SaleItem
	for _, item := range items {
		if strings.EqualFold(item.Model, name) {
			out = append(out, item)
		}
	}
	return out
}
func salePricing(items []reseller.SaleItem) *userSupportedModelPricing {
	if len(items) == 0 {
		return nil
	}
	p := &userSupportedModelPricing{Intervals: []userPricingIntervalDTO{}}
	for _, item := range items {
		switch item.Unit {
		case reseller.Token:
			p.BillingMode = string(service.BillingModeToken)
			for k, v := range item.TokenPrices {
				price := v.Shift(-6).InexactFloat64()
				switch k {
				case "input":
					p.InputPrice = &price
				case "output":
					if item.Spec == "" {
						p.OutputPrice = &price
					} else {
						p.Intervals = append(p.Intervals, userPricingIntervalDTO{TierLabel: item.Spec, OutputPrice: &price})
					}
				case "cacheRead":
					p.CacheReadPrice = &price
				case "cacheWrite":
					p.CacheWritePrice = &price
				case "imageInput":
					p.ImageInputPrice = &price
				case "imageOutput":
					p.ImageOutputPrice = &price
				}
			}
		default:
			p.BillingMode = map[string]string{reseller.Request: "per_request", reseller.Second: "video", reseller.Image: "image"}[item.Unit]
			price := item.Price.InexactFloat64()
			if item.Spec == "" {
				p.PerRequestPrice = &price
			} else {
				p.Intervals = append(p.Intervals, userPricingIntervalDTO{TierLabel: item.Spec, PerRequestPrice: &price})
			}
		}
	}
	return p
}
func retailPlaza(groups []service.PlazaGroup, quotes map[int64]reseller.Quote, language string) []modelPlazaGroup {
	out := []modelPlazaGroup{}
	for _, g := range groups {
		q, ok := quotes[g.ID]
		if !ok || g.IsExclusive {
			continue
		}
		items := q.Offers()
		name, desc := g.I18n.Localize(language, g.Name, g.Description)
		entry := modelPlazaGroup{ID: g.ID, Name: name, Description: desc, Platform: g.Platform, SubscriptionType: g.SubscriptionType, RateMultiplier: q.Retail.InexactFloat64(), LongContextPricingEnabled: g.LongContextPricingEnabled}
		for _, m := range g.Models {
			sales := saleForModel(items, m.Name)
			if len(sales) == 0 {
				continue
			}
			entry.Models = append(entry.Models, modelPlazaModel{Name: m.Name, Platform: m.Platform, Pricing: salePricing(sales), SaleItems: sales})
		}
		if len(entry.Models) > 0 {
			out = append(out, entry)
		}
	}
	return out
}

// Fetch by owned usage IDs in one query. The client never receives a
// settlement snapshot, a purchase price or another tenant's key metadata.
func attachRetailUsage(c *gin.Context, items []dto.UsageLog) error {
	ctx := c.Request.Context()
	scope := reseller.From(ctx)
	if scope.Site.ID == 0 || len(items) == 0 {
		return nil
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || scope.Store == nil {
		return reseller.ErrDenied
	}
	ids := make([]int64, 0, len(items))
	for i := range items {
		ids = append(ids, items[i].ID)
	}
	meters, err := scope.Store.SaleMeters(ctx, subject.UserID, ids)
	if err != nil {
		return err
	}
	for i := range items {
		if m, ok := meters[items[i].ID]; ok {
			items[i].SaleUnit = m.Unit
			items[i].SaleQuantity = m.Quantity
			items[i].SaleSpec = m.Spec
		}
	}
	c.Header("Cache-Control", "private, no-store")
	return nil
}

func tenantModels(c *gin.Context, k *service.APIKey) bool {
	if k == nil || k.ResellerQuote == nil || k.Group == nil {
		return false
	}
	c.Header("Cache-Control", "private, no-store")
	names := k.FilterModels(k.ResellerQuote.Models())
	writeModelsList(c, k.Group.Platform, names)
	return true
}
