package admin

import (
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// ModelLimitPresetRequest is the create/update body for a model configuration preset.
type ModelLimitPresetRequest struct {
	Name        string                                `json:"name"`
	GroupID     int64                                 `json:"group_id"`
	ModelLimits []service.SubscriptionModelLimitInput `json:"model_limits"`
}

type modelLimitPresetResponse struct {
	ID          int64                                 `json:"id"`
	Name        string                                `json:"name"`
	GroupID     int64                                 `json:"group_id"`
	LimitType   string                                `json:"limit_type"`
	ModelLimits []service.SubscriptionModelLimitInput `json:"model_limits"`
	CreatedAt   time.Time                             `json:"created_at"`
	UpdatedAt   time.Time                             `json:"updated_at"`
}

// Presets carry no user or subscription data, so the scoped-admin
// subscription field projection (adminSubscriptionResponse) does not apply;
// access is gated by the subscriptions.read / subscriptions.assign route
// permissions instead.
func toModelLimitPresetResponse(preset *service.SubscriptionModelLimitPreset) modelLimitPresetResponse {
	limits := preset.ModelLimits
	if limits == nil {
		limits = []service.SubscriptionModelLimitInput{}
	}
	return modelLimitPresetResponse{
		ID:          preset.ID,
		Name:        preset.Name,
		GroupID:     preset.GroupID,
		LimitType:   preset.LimitType,
		ModelLimits: limits,
		CreatedAt:   preset.CreatedAt,
		UpdatedAt:   preset.UpdatedAt,
	}
}

// ListModelLimitPresets handles listing model configuration presets, optionally
// filtered by group.
// GET /api/v1/admin/subscriptions/model-limit-presets?group_id=
func (h *SubscriptionHandler) ListModelLimitPresets(c *gin.Context) {
	var groupID *int64
	if groupIDStr := c.Query("group_id"); groupIDStr != "" {
		id, err := strconv.ParseInt(groupIDStr, 10, 64)
		if err != nil {
			response.BadRequest(c, "Invalid group ID")
			return
		}
		groupID = &id
	}

	presets, err := h.subscriptionService.ListModelLimitPresets(c.Request.Context(), groupID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	out := make([]modelLimitPresetResponse, 0, len(presets))
	for i := range presets {
		out = append(out, toModelLimitPresetResponse(&presets[i]))
	}
	response.Success(c, out)
}

// CreateModelLimitPreset handles creating a model configuration preset.
// POST /api/v1/admin/subscriptions/model-limit-presets
func (h *SubscriptionHandler) CreateModelLimitPreset(c *gin.Context) {
	var req ModelLimitPresetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	preset, err := h.subscriptionService.CreateModelLimitPreset(c.Request.Context(), &service.SubscriptionModelLimitPresetInput{
		Name:        req.Name,
		GroupID:     req.GroupID,
		ModelLimits: req.ModelLimits,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	response.Success(c, toModelLimitPresetResponse(preset))
}

// UpdateModelLimitPreset handles replacing a model configuration preset.
// PUT /api/v1/admin/subscriptions/model-limit-presets/:preset_id
func (h *SubscriptionHandler) UpdateModelLimitPreset(c *gin.Context) {
	presetID, err := strconv.ParseInt(c.Param("preset_id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid preset ID")
		return
	}

	var req ModelLimitPresetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	preset, err := h.subscriptionService.UpdateModelLimitPreset(c.Request.Context(), presetID, &service.SubscriptionModelLimitPresetInput{
		Name:        req.Name,
		GroupID:     req.GroupID,
		ModelLimits: req.ModelLimits,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	response.Success(c, toModelLimitPresetResponse(preset))
}

// DeleteModelLimitPreset handles deleting a model configuration preset.
// Available models already snapshotted onto subscriptions are not affected.
// DELETE /api/v1/admin/subscriptions/model-limit-presets/:preset_id
func (h *SubscriptionHandler) DeleteModelLimitPreset(c *gin.Context) {
	presetID, err := strconv.ParseInt(c.Param("preset_id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid preset ID")
		return
	}

	if err := h.subscriptionService.DeleteModelLimitPreset(c.Request.Context(), presetID); err != nil {
		response.ErrorFrom(c, err)
		return
	}

	response.Success(c, gin.H{"message": "Model configuration preset deleted successfully"})
}
