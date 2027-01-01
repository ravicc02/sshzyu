package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/reseller"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"strings"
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
func tenantModels(c *gin.Context, k *service.APIKey) bool {
	if k == nil || k.ResellerQuote == nil || k.Group == nil {
		return false
	}
	c.Header("Cache-Control", "private, no-store")
	names := k.FilterModels(k.ResellerQuote.Models())
	writeModelsList(c, k.Group.Platform, names)
	return true
}
