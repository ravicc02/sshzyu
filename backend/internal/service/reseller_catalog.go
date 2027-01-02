package service

import (
	"context"
	"sort"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/reseller"
	"github.com/shopspring/decimal"
)

// ResellerCards enumerates public model IDs, not upstream credentials. A
// channel isn't required: account mappings and composite routes still apply.
func (s *ModelPlazaService) ResellerCards(ctx context.Context, ids []int64) (map[int64][]reseller.Card, error) {
	out := make(map[int64][]reseller.Card, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	channels, err := s.channelRepo.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	byGroup := map[int64]*Channel{}
	for i := range channels {
		ch := &channels[i]
		if ch.Status == StatusActive {
			for _, id := range ch.GroupIDs {
				byGroup[id] = ch
			}
		}
	}
	for _, id := range ids {
		g, err := s.groupRepo.GetByIDLite(ctx, id)
		if err != nil {
			return nil, err
		}
		if g == nil || g.Status != StatusActive || g.IsSubscriptionType() {
			continue
		}
		ch := byGroup[id]
		if ch == nil {
			ch = &Channel{ModelPricing: g.ModelPricing}
		}
		models, err := groupSupportedModels(ctx, s.accountRepo, s.routeRepo, s.pricingService, ch, g)
		if err != nil {
			return nil, err
		}
		seen := map[string]bool{}
		for _, m := range models {
			k := strings.ToLower(strings.TrimSpace(m.Name))
			if k == "" || seen[k] || strings.ContainsAny(k, "*?") || strings.HasPrefix(k, groupProviderRateModelPrefix) {
				continue
			}
			seen[k] = true
			cards := s.resellerModelCards(ctx, g, m)
			out[id] = append(out[id], cards...)
		}
		sort.SliceStable(out[id], func(i, j int) bool {
			a, b := out[id][i], out[id][j]
			if a.Model != b.Model {
				return a.Model < b.Model
			}
			if a.Unit != b.Unit {
				return a.Unit < b.Unit
			}
			return a.Spec < b.Spec
		})
	}
	return out, nil
}
func modelBrand(name string) string {
	name = strings.ToLower(name)
	for _, pair := range [][2]string{{"claude", "Claude"}, {"gpt", "GPT"}, {"codex", "GPT"}, {"gemini", "Gemini"}, {"nano-banana", "Gemini"}, {"grok", "Grok"}, {"doubao", "豆包"}, {"seedance", "豆包"}, {"seedream", "豆包"}, {"deepseek", "DeepSeek"}, {"minimax", "MiniMax"}, {"kimi", "Kimi"}, {"glm-", "智谱"}, {"qwen", "通义千问"}, {"veo-", "Gemini"}} {
		if strings.Contains(name, pair[0]) {
			return pair[1]
		}
	}
	return "待分类"
}
func meterUnit(mode BillingMode) string {
	switch mode {
	case BillingModeVideo:
		return reseller.Second
	case BillingModePerRequest:
		return reseller.Request
	case BillingModeImage:
		return reseller.Image
	case BillingModeToken, "":
		return reseller.Token
	}
	return "other"
}
func dollar(v float64) *decimal.Decimal { d := decimal.NewFromFloat(v).Round(10); return &d }
func (s *ModelPlazaService) resellerModelCards(ctx context.Context, g *Group, m SupportedModel) []reseller.Card {
	model := m.Name
	alias := strings.TrimSpace(m.RouteTarget)
	name := strings.ToLower(model + " " + alias)
	resolve := func(v string) *ResolvedPricing {
		return s.resolver.Resolve(ctx, PricingInput{Model: v, Group: g, GroupID: &g.ID})
	}
	resolved := resolve(model)
	if alias != "" && alias != model && resolved.Source != PricingSourceGroup && resolved.Source != PricingSourceChannel {
		if alt := resolve(alias); alt.Source == PricingSourceGroup || alt.Source == PricingSourceChannel || resolved.BasePricing == nil && alt.BasePricing != nil {
			resolved = alt
			model = alias
		}
	}
	cfg := resolved.channelPricing
	configured := cfg != nil && (resolved.Source == PricingSourceGroup || resolved.Source == PricingSourceChannel)
	tokenVideo := HasVideoTokenPriceIntervals(resolved.Intervals) || cfg != nil && HasVideoTokenPriceIntervals(cfg.Intervals)
	video := tokenVideo || resolved.Mode == BillingModeVideo || strings.Contains(name, "seedance") || strings.Contains(name, "video") || strings.Contains(name, "veo-") || m.Platform == PlatformVideo
	image := !video && (resolved.Mode == BillingModeImage || isOpenAIImageGenerationModel(model) || isGeminiCompatibleImageModel(model) || strings.Contains(name, "seedream") || strings.Contains(name, "nano-banana") || strings.Contains(name, "-image-"))
	c := reseller.Card{Model: m.Name, Alias: alias, Provider: modelBrand(name), Capability: "text", Source: resolved.Source, Unit: meterUnit(resolved.Mode)}
	if video {
		c.Capability = "video"
	} else if image {
		c.Capability = "image"
	}
	// The kind of content alone never determines the unit. Dedicated media
	// endpoints use exactly the override precedence in openai_gateway_usage.
	if video && (!configured || resolved.Mode != BillingModeToken) {
		if resolved.Mode == BillingModeImage {
			c.Unit = reseller.Request
		}
		if !configured {
			c.Unit = reseller.Second
		}
	}
	if image && (!configured || g.ImageCountBilling && resolved.Mode == BillingModeToken) {
		c.Unit = reseller.Image
		configured = false
	}
	if c.Unit == reseller.Token {
		c.Base = dollar(1)
		c.TokenPrices = map[string]decimal.Decimal{}
		if p := resolved.BasePricing; p != nil {
			for k, v := range map[string]float64{"input": p.InputPricePerToken, "output": p.OutputPricePerToken, "cacheRead": p.CacheReadPricePerToken, "cacheWrite": p.CacheCreationPricePerToken, "imageInput": p.ImageInputPricePerToken, "imageOutput": p.ImageOutputPricePerToken} {
				if v > 0 {
					c.TokenPrices[k] = decimal.NewFromFloat(v).Shift(6)
				}
			}
		}
		if tokenVideo && cfg != nil {
			var result []reseller.Card
			for _, iv := range cfg.Intervals {
				if IsVideoTokenPriceTier(iv.TierLabel) && iv.OutputPrice != nil {
					t := c
					t.Spec = iv.TierLabel
					t.TokenPrices = map[string]decimal.Decimal{"output": decimal.NewFromFloat(*iv.OutputPrice).Shift(6)}
					result = append(result, t)
				}
			}
			if len(result) > 0 {
				return result
			}
		}
		if len(c.TokenPrices) == 0 {
			c.Issue = "缺少 Token 价卡"
			c.Base = nil
		}
		return []reseller.Card{c}
	}
	rows := []reseller.Card{}
	bySpec := map[string]int{}
	put := func(spec, unit, source string, v float64) {
		x := c
		x.Spec = spec
		x.Unit = unit
		x.Source = source
		x.Base = dollar(v)
		if v < 0 {
			x.Issue = "价格无效"
			x.Base = nil
		}
		k := strings.ToLower(spec)
		if i, ok := bySpec[k]; ok {
			rows[i] = x
			return
		}
		bySpec[k] = len(rows)
		rows = append(rows, x)
	}
	if configured && cfg != nil {
		for _, iv := range resolved.RequestTiers {
			if iv.PerRequestPrice != nil && iv.TierLabel != "" {
				put(iv.TierLabel, c.Unit, c.Source, *iv.PerRequestPrice)
			}
		}
		if cfg.PerRequestPrice != nil {
			put("", c.Unit, c.Source, *cfg.PerRequestPrice)
		}
	}
	if c.Unit == reseller.Image && image {
		for _, size := range []string{"1K", "2K", "4K", "8K"} {
			if _, ok := bySpec[strings.ToLower(size)]; ok && c.Source == PricingSourceGroup {
				continue
			}
			if configured && c.Source == PricingSourceGroup && cfg.PerRequestPrice != nil {
				put(size, c.Unit, c.Source, *cfg.PerRequestPrice)
				continue
			}
			if v := g.GetImagePrice(size); v != nil {
				put(size, c.Unit, "group_image", *v)
				continue
			}
			if _, ok := bySpec[strings.ToLower(size)]; ok {
				continue
			}
			if configured && cfg.PerRequestPrice != nil {
				put(size, c.Unit, c.Source, *cfg.PerRequestPrice)
			} else if !configured {
				put(size, c.Unit, "base_image", s.billingService.getImageUnitPrice(model, size, nil))
			}
		}
	}
	if video && (!configured || resolved.Source != PricingSourceGroup) {
		for _, size := range []string{"480p", "720p", "1080p"} {
			if v := g.GetVideoPriceForModel(model, size); v != nil {
				put(size, reseller.Second, "group_video", *v)
			} else if !configured {
				if v, ok := getDefaultGrokImagineVideoPrice(model, size); ok {
					put(size, reseller.Second, "base_video", v)
				}
			}
		}
	}
	if len(rows) == 0 {
		c.Issue = "缺少匹配的计量价卡"
		return []reseller.Card{c}
	}
	return rows
}
