package service

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

func runForwardImagesMock(t *testing.T, resp *http.Response) (*httptest.ResponseRecorder, *httpUpstreamRecorder, *OpenAIForwardResult, error) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	body := []byte(`{"model":"gpt-image-2","prompt":"draw a cat","stream":true,"partial_images":2}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/images/generations", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	upstream := &httpUpstreamRecorder{resp: resp}
	svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
	parsed, err := svc.ParseOpenAIImagesRequest(c, body)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	account := &Account{ID: 422, Name: "sixoner-image", Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
		Credentials: map[string]any{"api_key": "test", "base_url": "https://image-upstream.example/v1"}}
	result, err := svc.ForwardImages(context.Background(), c, account, body, parsed, "")
	return rec, upstream, result, err
}

// 上游忽略 stream=false 回 200 空 SSE：判故障转移，不记成功，客户端无字节。
func TestForwardImagesEmptySSEStreamFailover(t *testing.T) {
	rec, upstream, result, err := runForwardImagesMock(t, &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
		Body:       io.NopCloser(strings.NewReader("")),
	})
	var failover *UpstreamFailoverError
	if !errors.As(err, &failover) {
		t.Fatalf("want UpstreamFailoverError, got result=%+v err=%v", result, err)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("client must receive nothing before failover, got %q", rec.Body.String())
	}
	if gjson.GetBytes(upstream.lastBody, "stream").Bool() {
		t.Fatalf("upstream request must force stream=false: %s", upstream.lastBody)
	}
	if gjson.GetBytes(upstream.lastBody, "partial_images").Exists() {
		t.Fatalf("partial_images must be dropped: %s", upstream.lastBody)
	}
}

// 正常：上游非流式 JSON，客户端流式收到包装 SSE completed + [DONE]。
func TestForwardImagesJSONWrappedAsSSE(t *testing.T) {
	rec, _, result, err := runForwardImagesMock(t, &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"created":1,"data":[{"b64_json":"AAA"}],"usage":{"total_tokens":5}}`)),
	})
	if err != nil || result == nil || result.ImageCount != 1 {
		t.Fatalf("want success 1 image, result=%+v err=%v", result, err)
	}
	if !strings.Contains(rec.Body.String(), "event: image_generation.completed") || !strings.Contains(rec.Body.String(), "data: [DONE]") {
		t.Fatalf("want SSE wrap, got %s", rec.Body.String())
	}
}

// 上游 200 JSON 0 图无错误信封：故障转移，客户端无字节。
func TestForwardImagesEmptyJSONFailover(t *testing.T) {
	rec, _, _, err := runForwardImagesMock(t, &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"created":1,"data":[]}`)),
	})
	var failover *UpstreamFailoverError
	if !errors.As(err, &failover) || rec.Body.Len() != 0 {
		t.Fatalf("want failover + empty client body, err=%v body=%q", err, rec.Body.String())
	}
}

// 正常 SSE 流（上游仍流式且有图）照常透传成功，partial 不误判。
func TestForwardImagesNormalSSEStream(t *testing.T) {
	sse := "event: image_generation.partial_image\ndata: {\"type\":\"image_generation.partial_image\",\"partial_image_b64\":\"BBB\"}\n\n" +
		"event: image_generation.completed\ndata: {\"type\":\"image_generation.completed\",\"b64_json\":\"AAA\"}\n\n" +
		"data: [DONE]\n\n"
	rec, _, result, err := runForwardImagesMock(t, &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
		Body:       io.NopCloser(strings.NewReader(sse)),
	})
	if err != nil || result == nil || result.ImageCount != 1 {
		t.Fatalf("want success 1 image, result=%+v err=%v", result, err)
	}
	if !strings.Contains(rec.Body.String(), "partial_image") {
		t.Fatalf("partial event must pass through: %s", rec.Body.String())
	}
}

// multipart 编辑同样强制 stream=false 并删 partial_images。
func TestForceOpenAIImagesNonStreamingMultipart(t *testing.T) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("model", "gpt-image-2")
	_ = w.WriteField("stream", "true")
	_ = w.WriteField("partial_images", "2")
	_ = w.WriteField("prompt", "edit")
	_ = w.Close()
	out, ct, err := forceOpenAIImagesNonStreamingBody(buf.Bytes(), w.FormDataContentType())
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if !strings.Contains(s, "false") || strings.Contains(s, "partial_images") || !strings.Contains(s, "edit") {
		t.Fatalf("bad multipart rewrite ct=%s body=%s", ct, s)
	}
}
