package service

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/reseller"
)

// The upstream adapter invokes this before returning an accepted video ID.
// Only this request can provide the authenticated public model and group.
type mediaAdmissionKey struct{}
type mediaAdmission struct {
	key      *APIKey
	accepted string
	endpoint GrokMediaEndpoint
}

func WithMediaAdmission(ctx context.Context, k *APIKey, endpoint GrokMediaEndpoint, accepted string) context.Context {
	if k == nil || k.ResellerQuote == nil {
		return ctx
	}
	return context.WithValue(ctx, mediaAdmissionKey{}, mediaAdmission{k, accepted, endpoint})
}
func persistMediaAdmission(ctx context.Context, accountID int64, result *OpenAIForwardResult) error {
	admission, ok := ctx.Value(mediaAdmissionKey{}).(mediaAdmission)
	if !ok || admission.accepted == "" {
		return nil
	}
	scope := reseller.From(ctx)
	q := *admission.key.ResellerQuote
	if result == nil || result.ResponseID == "" || scope.Store == nil || len(q.Cards) == 0 {
		return reseller.ErrMeter
	}
	q.TaskKind = "video"
	q.TaskID = strings.TrimSpace(result.ResponseID)
	hasRef := result.HasReferenceVideo || reseller.RequestSpec(ctx) == VideoTokenPriceWithReference
	pending := GrokVideoPendingBilling{Model: result.Model, BillingModel: firstNonEmpty(result.BillingModel, result.Model, q.Model), OriginalModel: q.Model, UpstreamModel: result.UpstreamModel,
		VideoResolution: result.VideoResolution, VideoDurationSeconds: result.VideoDurationSeconds, HasReferenceVideo: hasRef, CreatedAt: admission.accepted}
	if !admission.endpoint.IsVideoAPI() && !admission.endpoint.IsSeedance() {
		pending.VideoResolution = NormalizeVideoBillingResolutionOrDefault(pending.VideoResolution)
		pending.VideoDurationSeconds = NormalizeVideoBillingDurationSecondsOrDefault(pending.VideoDurationSeconds)
	}
	return scope.Store.SaveTask(ctx, q, accountID, pending)
}
func pendingForTask(ctx context.Context, requestID string, uid, kid int64) (*GrokVideoPendingBilling, bool, error) {
	if reseller.ID(ctx) == 0 {
		return nil, false, nil
	}
	m, ok := ctx.Value(mediaAdmissionKey{}).(mediaAdmission)
	if !ok || m.key.ResellerTask == nil {
		return nil, true, reseller.ErrMeter
	}
	task := m.key.ResellerTask
	q := task.Quote
	if requestID != q.TaskID || uid != q.CustomerID || kid != q.KeyID || q.TenantID != reseller.ID(ctx) {
		return nil, true, reseller.ErrDenied
	}
	var p GrokVideoPendingBilling
	if json.Unmarshal(task.Metadata, &p) != nil || p.BillingModel == "" {
		return nil, true, reseller.ErrMeter
	}
	return &p, true, nil
}
func (k *APIKey) TenantVideoUnit() string {
	if k != nil && k.ResellerQuote != nil && len(k.ResellerQuote.Cards) > 0 {
		return k.ResellerQuote.Cards[0].Unit
	}
	return ""
}
func (k *APIKey) ValidateVideoAdmission(ctx context.Context, ep GrokMediaEndpoint, model, resolution string, reference bool) error {
	if k == nil || k.ResellerQuote == nil {
		return nil
	}
	q := k.ResellerQuote
	if q.Model == "" || len(q.Cards) == 0 {
		return reseller.ErrPrice
	}
	unit := k.TenantVideoUnit()
	if ep.IsSeedance() && unit != reseller.Token {
		return reseller.ErrMeter
	}
	if unit == reseller.Token {
		resolution = ""
		for _, c := range q.Cards {
			if IsVideoTokenPriceTier(c.Spec) {
				resolution = VideoTokenPriceNoReference
				if reference || reseller.RequestSpec(ctx) == VideoTokenPriceWithReference {
					resolution = VideoTokenPriceWithReference
				}
				break
			}
		}
	} else if unit == reseller.Second {
		resolution = NormalizeVideoBillingResolutionForModel(model, resolution)
	}
	card, err := q.CardFor(model, "", resolution)
	if err != nil {
		return err
	}
	if card.Unit != reseller.Second && card.Unit != reseller.Request && card.Unit != reseller.Token {
		return reseller.ErrMeter
	}
	if card.Unit == reseller.Token && !card.TokenPrices["output"].IsPositive() {
		return reseller.ErrPrice
	}
	if q.Item(card).Issue != "" {
		return reseller.ErrPrice
	}
	return nil
}
