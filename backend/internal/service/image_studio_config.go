package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// SettingKeyImageStudioConfig 是生图工作室管理员配置的单个 JSON setting key。
const SettingKeyImageStudioConfig = "image_studio_config"

// 生图工作室流式模式：
//   - user_default_on：工作室默认开启流式，用户可关；网关允许流式透传。
//   - user_default_off：工作室默认关闭流式，用户可开；网关允许流式透传。
//   - force_off：管理员强制关闭，工作室不提供流式开关，网关一律非流式。
const (
	ImageStudioStreamModeUserDefaultOn  = "user_default_on"
	ImageStudioStreamModeUserDefaultOff = "user_default_off"
	ImageStudioStreamModeForceOff       = "force_off"
)

// ImageStudioSizeTiers 是 size_tiers 的全部合法档位（规范顺序）。
var ImageStudioSizeTiers = []string{"1K", "2K", "4K"}

// ImageStudioConfig 生图工作室管理员配置，整体存为单个 JSON setting。
type ImageStudioConfig struct {
	StreamMode        string   `json:"stream_mode"`
	PartialImages     int      `json:"partial_images"`
	DefaultSize       string   `json:"default_size"`
	SizeTiers         []string `json:"size_tiers"`
	DefaultFormat     string   `json:"default_format"`
	DefaultQuality    string   `json:"default_quality"`
	DefaultModeration string   `json:"default_moderation"`
	DefaultN          int      `json:"default_n"`
	MaxN              int      `json:"max_n"`
}

// DefaultImageStudioConfig 返回生图工作室默认配置。
func DefaultImageStudioConfig() ImageStudioConfig {
	return ImageStudioConfig{
		StreamMode:        ImageStudioStreamModeUserDefaultOff,
		PartialImages:     2,
		DefaultSize:       "auto",
		SizeTiers:         append([]string(nil), ImageStudioSizeTiers...),
		DefaultFormat:     "png",
		DefaultQuality:    "auto",
		DefaultModeration: "auto",
		DefaultN:          1,
		MaxN:              4,
	}
}

var imageStudioSizePattern = regexp.MustCompile(`^([0-9]+)x([0-9]+)$`)

// validImageStudioSize 判断 default_size 是否为 auto 或正整数 WxH。
func validImageStudioSize(size string) bool {
	if size == "auto" {
		return true
	}
	m := imageStudioSizePattern.FindStringSubmatch(size)
	if m == nil {
		return false
	}
	w, errW := strconv.Atoi(m[1])
	h, errH := strconv.Atoi(m[2])
	return errW == nil && errH == nil && w > 0 && h > 0
}

func normalizeImageStudioEnum(value string, allowed []string, fallback string) string {
	v := strings.ToLower(strings.TrimSpace(value))
	for _, item := range allowed {
		if v == item {
			return v
		}
	}
	return fallback
}

// NormalizeImageStudioConfig 宽容归一化：非法/缺失字段回落默认值、数值钳制、
// size_tiers 过滤去重并按规范顺序排列（空集回落全部档位）。
// 读取已存配置时用它，保证任何历史/手改数据都不会把工作室带崩。
func NormalizeImageStudioConfig(cfg ImageStudioConfig) ImageStudioConfig {
	def := DefaultImageStudioConfig()
	out := cfg
	out.StreamMode = normalizeImageStudioEnum(cfg.StreamMode,
		[]string{ImageStudioStreamModeUserDefaultOn, ImageStudioStreamModeUserDefaultOff, ImageStudioStreamModeForceOff},
		def.StreamMode)
	if out.PartialImages < 0 {
		out.PartialImages = 0
	}
	if out.PartialImages > 3 {
		out.PartialImages = 3
	}
	out.DefaultSize = strings.ToLower(strings.TrimSpace(cfg.DefaultSize))
	if !validImageStudioSize(out.DefaultSize) {
		out.DefaultSize = def.DefaultSize
	}
	seen := make(map[string]bool, len(cfg.SizeTiers))
	for _, tier := range cfg.SizeTiers {
		seen[strings.ToUpper(strings.TrimSpace(tier))] = true
	}
	out.SizeTiers = nil
	for _, tier := range ImageStudioSizeTiers {
		if seen[tier] {
			out.SizeTiers = append(out.SizeTiers, tier)
		}
	}
	if len(out.SizeTiers) == 0 {
		out.SizeTiers = def.SizeTiers
	}
	out.DefaultFormat = normalizeImageStudioEnum(cfg.DefaultFormat,
		[]string{"png", "jpeg", "webp"}, def.DefaultFormat)
	out.DefaultQuality = normalizeImageStudioEnum(cfg.DefaultQuality,
		[]string{"auto", "low", "medium", "high"}, def.DefaultQuality)
	out.DefaultModeration = normalizeImageStudioEnum(cfg.DefaultModeration,
		[]string{"auto", "low"}, def.DefaultModeration)
	if out.DefaultN < 1 {
		out.DefaultN = def.DefaultN
	}
	if out.MaxN < 1 {
		out.MaxN = def.MaxN
	}
	if out.MaxN < out.DefaultN {
		out.MaxN = out.DefaultN
	}
	return out
}

// ValidateImageStudioConfig 严格校验管理员提交的配置（保存路径用）：
// 任一字段非法即报错，不做静默修正。大小写/空白先归一再判，与 Normalize 口径一致。
func ValidateImageStudioConfig(cfg ImageStudioConfig) error {
	invalid := func(msg string) error {
		return infraerrors.BadRequest("INVALID_IMAGE_STUDIO_CONFIG", msg)
	}
	switch strings.ToLower(strings.TrimSpace(cfg.StreamMode)) {
	case ImageStudioStreamModeUserDefaultOn, ImageStudioStreamModeUserDefaultOff, ImageStudioStreamModeForceOff:
	default:
		return invalid(fmt.Sprintf("stream_mode must be one of %s, %s, %s",
			ImageStudioStreamModeUserDefaultOn, ImageStudioStreamModeUserDefaultOff, ImageStudioStreamModeForceOff))
	}
	if cfg.PartialImages < 0 || cfg.PartialImages > 3 {
		return invalid("partial_images must be between 0 and 3")
	}
	if !validImageStudioSize(strings.ToLower(strings.TrimSpace(cfg.DefaultSize))) {
		return invalid("default_size must be auto or WxH")
	}
	if len(cfg.SizeTiers) == 0 {
		return invalid("size_tiers must not be empty")
	}
	seen := make(map[string]bool, len(cfg.SizeTiers))
	for _, tier := range cfg.SizeTiers {
		t := strings.ToUpper(strings.TrimSpace(tier))
		allowed := false
		for _, item := range ImageStudioSizeTiers {
			if t == item {
				allowed = true
				break
			}
		}
		if !allowed {
			return invalid(fmt.Sprintf("size_tiers contains unknown tier %q", tier))
		}
		if seen[t] {
			return invalid(fmt.Sprintf("size_tiers contains duplicate tier %q", tier))
		}
		seen[t] = true
	}
	switch strings.ToLower(strings.TrimSpace(cfg.DefaultFormat)) {
	case "png", "jpeg", "webp":
	default:
		return invalid("default_format must be one of png, jpeg, webp")
	}
	switch strings.ToLower(strings.TrimSpace(cfg.DefaultQuality)) {
	case "auto", "low", "medium", "high":
	default:
		return invalid("default_quality must be one of auto, low, medium, high")
	}
	switch strings.ToLower(strings.TrimSpace(cfg.DefaultModeration)) {
	case "auto", "low":
	default:
		return invalid("default_moderation must be one of auto, low")
	}
	if cfg.DefaultN < 1 {
		return invalid("default_n must be at least 1")
	}
	if cfg.MaxN < 1 {
		return invalid("max_n must be at least 1")
	}
	if cfg.DefaultN > cfg.MaxN {
		return invalid("default_n must not exceed max_n")
	}
	return nil
}

// parseImageStudioConfig 解析已存 JSON：缺失/坏 JSON 回默认；
// 以默认值为底叠加已存字段（缺字段保留默认，显式 0 值不被吞），再归一化。
func parseImageStudioConfig(raw string) ImageStudioConfig {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return DefaultImageStudioConfig()
	}
	cfg := DefaultImageStudioConfig()
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		slog.Warn("[Setting] parse image_studio_config failed, using defaults", "error", err)
		return DefaultImageStudioConfig()
	}
	return NormalizeImageStudioConfig(cfg)
}

// GetImageStudioConfig 读取生图工作室配置；key 缺失/坏 JSON 回默认（不报错），
// 仅仓储层其它错误才返回 error（同时回默认，调用方按需降级）。
func (s *SettingService) GetImageStudioConfig(ctx context.Context) (*ImageStudioConfig, error) {
	def := DefaultImageStudioConfig()
	if s == nil || s.settingRepo == nil {
		return &def, nil
	}
	raw, err := s.settingRepo.GetValue(ctx, SettingKeyImageStudioConfig)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return &def, nil
		}
		return &def, fmt.Errorf("get image studio config: %w", err)
	}
	cfg := parseImageStudioConfig(raw)
	return &cfg, nil
}
