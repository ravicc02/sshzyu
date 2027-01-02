package service

import (
	"bytes"
	"context"
	"mime/multipart"
	"reflect"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
)

func TestDefaultImageStudioConfig(t *testing.T) {
	want := ImageStudioConfig{
		StreamMode:        ImageStudioStreamModeUserDefaultOff,
		PartialImages:     2,
		DefaultSize:       "auto",
		SizeTiers:         []string{"1K", "2K", "4K"},
		DefaultFormat:     "png",
		DefaultQuality:    "auto",
		DefaultModeration: "auto",
		DefaultN:          1,
		MaxN:              4,
	}
	if got := DefaultImageStudioConfig(); !reflect.DeepEqual(got, want) {
		t.Fatalf("default = %+v, want %+v", got, want)
	}
	if err := ValidateImageStudioConfig(want); err != nil {
		t.Fatalf("default must validate: %v", err)
	}
}

func TestNormalizeImageStudioConfig(t *testing.T) {
	got := NormalizeImageStudioConfig(ImageStudioConfig{
		StreamMode:        " FORCE_OFF ",
		PartialImages:     9,
		DefaultSize:       "1024X1536",
		SizeTiers:         []string{"4k", "1K", "4K", "8K"},
		DefaultFormat:     "WEBP",
		DefaultQuality:    "bogus",
		DefaultModeration: "low",
		DefaultN:          3,
		MaxN:              2,
	})
	want := ImageStudioConfig{
		StreamMode:        ImageStudioStreamModeForceOff,
		PartialImages:     3,
		DefaultSize:       "1024x1536",
		SizeTiers:         []string{"1K", "4K"},
		DefaultFormat:     "webp",
		DefaultQuality:    "auto",
		DefaultModeration: "low",
		DefaultN:          3,
		MaxN:              3,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("normalize = %+v, want %+v", got, want)
	}

	// 全非法/空值回落默认（partial 0 是合法显式值，归一化保留）。
	got = NormalizeImageStudioConfig(ImageStudioConfig{StreamMode: "x", PartialImages: -1, DefaultSize: "big"})
	want = DefaultImageStudioConfig()
	want.PartialImages = 0
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("normalize invalid = %+v, want %+v", got, want)
	}
}

func TestValidateImageStudioConfig(t *testing.T) {
	valid := DefaultImageStudioConfig()
	valid.StreamMode = ImageStudioStreamModeUserDefaultOn
	valid.PartialImages = 0
	valid.DefaultSize = "2048x2048"
	valid.SizeTiers = []string{"2K"}
	if err := ValidateImageStudioConfig(valid); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}

	cases := map[string]func(*ImageStudioConfig){
		"stream_mode":      func(c *ImageStudioConfig) { c.StreamMode = "on" },
		"partial_high":     func(c *ImageStudioConfig) { c.PartialImages = 4 },
		"partial_negative": func(c *ImageStudioConfig) { c.PartialImages = -1 },
		"size":             func(c *ImageStudioConfig) { c.DefaultSize = "1024" },
		"size_zero":        func(c *ImageStudioConfig) { c.DefaultSize = "0x1024" },
		"tiers_empty":      func(c *ImageStudioConfig) { c.SizeTiers = nil },
		"tiers_unknown":    func(c *ImageStudioConfig) { c.SizeTiers = []string{"8K"} },
		"tiers_duplicate":  func(c *ImageStudioConfig) { c.SizeTiers = []string{"1K", "1k"} },
		"format":           func(c *ImageStudioConfig) { c.DefaultFormat = "gif" },
		"quality":          func(c *ImageStudioConfig) { c.DefaultQuality = "ultra" },
		"moderation":       func(c *ImageStudioConfig) { c.DefaultModeration = "strict" },
		"default_n_zero":   func(c *ImageStudioConfig) { c.DefaultN = 0 },
		"max_n_zero":       func(c *ImageStudioConfig) { c.MaxN = 0 },
		"default_over_max": func(c *ImageStudioConfig) { c.DefaultN, c.MaxN = 5, 4 },
	}
	for name, mutate := range cases {
		cfg := DefaultImageStudioConfig()
		mutate(&cfg)
		if err := ValidateImageStudioConfig(cfg); err == nil {
			t.Fatalf("%s: expected validation error", name)
		}
	}
}

func TestGetImageStudioConfig(t *testing.T) {
	ctx := context.Background()

	// 缺失 key 回默认。
	svc := NewSettingService(&imageStudioSettingRepoStub{values: map[string]string{}}, nil)
	cfg, err := svc.GetImageStudioConfig(ctx)
	if err != nil || !reflect.DeepEqual(*cfg, DefaultImageStudioConfig()) {
		t.Fatalf("missing key: cfg=%+v err=%v", cfg, err)
	}

	// 坏 JSON 回默认。
	svc = NewSettingService(&imageStudioSettingRepoStub{values: map[string]string{
		SettingKeyImageStudioConfig: "{not json",
	}}, nil)
	cfg, err = svc.GetImageStudioConfig(ctx)
	if err != nil || !reflect.DeepEqual(*cfg, DefaultImageStudioConfig()) {
		t.Fatalf("bad json: cfg=%+v err=%v", cfg, err)
	}

	// 部分字段：缺字段保留默认，显式 0 不被吞。
	svc = NewSettingService(&imageStudioSettingRepoStub{values: map[string]string{
		SettingKeyImageStudioConfig: `{"stream_mode":"force_off","partial_images":0,"size_tiers":["2K"]}`,
	}}, nil)
	cfg, err = svc.GetImageStudioConfig(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := DefaultImageStudioConfig()
	want.StreamMode = ImageStudioStreamModeForceOff
	want.PartialImages = 0
	want.SizeTiers = []string{"2K"}
	if !reflect.DeepEqual(*cfg, want) {
		t.Fatalf("partial json: cfg=%+v want=%+v", *cfg, want)
	}
}

func TestClampOpenAIImagesPartialImagesJSON(t *testing.T) {
	body := []byte(`{"model":"gpt-image-2","stream":true,"partial_images":3}`)
	out, _, err := clampOpenAIImagesPartialImages(body, "application/json", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := gjson.GetBytes(out, "partial_images").Int(); got != 1 {
		t.Fatalf("partial_images = %d, want clamped to 1: %s", got, out)
	}
	if !gjson.GetBytes(out, "stream").Bool() {
		t.Fatalf("stream must be preserved: %s", out)
	}

	// 未超过上限原样保留；未携带不补字段。
	out, _, err = clampOpenAIImagesPartialImages(body, "application/json", 3)
	if err != nil || string(out) != string(body) {
		t.Fatalf("within limit must be untouched: %s err=%v", out, err)
	}
	noPartial := []byte(`{"model":"gpt-image-2","stream":true}`)
	out, _, err = clampOpenAIImagesPartialImages(noPartial, "application/json", 0)
	if err != nil || gjson.GetBytes(out, "partial_images").Exists() {
		t.Fatalf("absent partial_images must stay absent: %s err=%v", out, err)
	}
}

func TestClampOpenAIImagesPartialImagesMultipart(t *testing.T) {
	build := func(partial string) ([]byte, string) {
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		_ = w.WriteField("model", "gpt-image-2")
		_ = w.WriteField("stream", "true")
		if partial != "" {
			_ = w.WriteField("partial_images", partial)
		}
		_ = w.WriteField("prompt", "edit")
		_ = w.Close()
		return buf.Bytes(), w.FormDataContentType()
	}

	body, ct := build("3")
	out, outCT, err := clampOpenAIImagesPartialImages(body, ct, 2)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if !strings.Contains(s, "partial_images") || !strings.Contains(s, "\r\n2\r\n") || strings.Contains(s, "\r\n3\r\n") {
		t.Fatalf("multipart partial not clamped ct=%s body=%s", outCT, s)
	}
	if !strings.Contains(s, "true") || !strings.Contains(s, "edit") {
		t.Fatalf("stream/prompt must be preserved: %s", s)
	}

	// 未超过上限不改写（连 boundary 都不变）。
	body, ct = build("1")
	out, outCT, err = clampOpenAIImagesPartialImages(body, ct, 2)
	if err != nil || outCT != ct || !bytes.Equal(out, body) {
		t.Fatalf("within limit must be untouched err=%v", err)
	}

	// 未携带 partial_images 不补字段。
	body, ct = build("")
	out, _, err = clampOpenAIImagesPartialImages(body, ct, 0)
	if err != nil || strings.Contains(string(out), "partial_images") {
		t.Fatalf("absent partial_images must stay absent: %s err=%v", out, err)
	}
}

// imageStudioSettingRepoStub 只实现 GetValue，其余方法不应被调用。
type imageStudioSettingRepoStub struct{ values map[string]string }

func (s *imageStudioSettingRepoStub) Get(context.Context, string) (*Setting, error) {
	return nil, ErrSettingNotFound
}
func (s *imageStudioSettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	if v, ok := s.values[key]; ok {
		return v, nil
	}
	return "", ErrSettingNotFound
}
func (s *imageStudioSettingRepoStub) Set(context.Context, string, string) error { return nil }
func (s *imageStudioSettingRepoStub) GetMultiple(context.Context, []string) (map[string]string, error) {
	return s.values, nil
}
func (s *imageStudioSettingRepoStub) SetMultiple(context.Context, map[string]string) error {
	return nil
}
func (s *imageStudioSettingRepoStub) GetAll(context.Context) (map[string]string, error) {
	return s.values, nil
}
func (s *imageStudioSettingRepoStub) Delete(context.Context, string) error { return nil }
