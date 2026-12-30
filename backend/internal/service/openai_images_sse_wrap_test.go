package service

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
)

func TestWrapOpenAIImagesJSONAsSSE(t *testing.T) {
	body := []byte(`{"created":123,"data":[{"b64_json":"AAA"},{"url":"https://example.com/a.png"}],"usage":{"total_tokens":10}}`)
	out := string(wrapOpenAIImagesJSONAsSSE(body, false))
	if strings.Count(out, "event: image_generation.completed") != 2 {
		t.Fatalf("want 2 completed events, got:\n%s", out)
	}
	for _, want := range []string{`"type":"image_generation.completed"`, `"b64_json":"AAA"`, `"url":"https://example.com/a.png"`, `"created_at":123`, `"usage":{"total_tokens":10}`, "data: [DONE]"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %s in:\n%s", want, out)
		}
	}
}

func TestWrapOpenAIImagesJSONAsSSEEdits(t *testing.T) {
	out := string(wrapOpenAIImagesJSONAsSSE([]byte(`{"data":[{"b64_json":"AAA"}]}`), true))
	if !strings.Contains(out, "event: image_edit.completed") {
		t.Fatalf("want image_edit.completed, got:\n%s", out)
	}
}

func TestWrapOpenAIImagesJSONAsSSEError(t *testing.T) {
	out := string(wrapOpenAIImagesJSONAsSSE([]byte(`{"error":{"message":"quota exhausted","type":"insufficient_quota"}}`), false))
	if !strings.Contains(out, "event: error") || !strings.Contains(out, "quota exhausted") || !strings.Contains(out, "data: [DONE]") {
		t.Fatalf("want SSE error event, got:\n%s", out)
	}
}

func TestWrapOpenAIImagesJSONAsSSEInvalid(t *testing.T) {
	out := string(wrapOpenAIImagesJSONAsSSE([]byte(`<html>bad gateway</html>`), false))
	if !strings.Contains(out, "event: error") || !strings.Contains(out, "data: [DONE]") {
		t.Fatalf("want SSE error event for non-JSON, got:\n%s", out)
	}
}

func TestWrapOpenAIImagesJSONAsSSENoData(t *testing.T) {
	out := string(wrapOpenAIImagesJSONAsSSE([]byte(`{"created":1}`), false))
	if !strings.Contains(out, "event: image_generation.completed") || !strings.Contains(out, "data: [DONE]") {
		t.Fatalf("want passthrough completed event, got:\n%s", out)
	}
}

// 客户端 stream=true、上游返回普通 JSON 时，下发的是 SSE 事件流，
// Content-Type 必须是 text/event-stream，不能透传上游的 application/json。
func TestHandleOpenAIImagesNonStreamingResponseStreamWrapContentType(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/images/generations", nil)
	resp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"created":123,"data":[{"b64_json":"AAA"}]}`)),
	}
	svc := &OpenAIGatewayService{}
	_, count, _, err := svc.handleOpenAIImagesNonStreamingResponse(
		context.Background(), resp, c, &Account{}, &OpenAIImagesRequest{Stream: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 1 {
		t.Fatalf("want image count 1, got %d", count)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("want Content-Type text/event-stream, got %q", ct)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "event: image_generation.completed") || !strings.Contains(body, "data: [DONE]") {
		t.Fatalf("want SSE completed + [DONE], got:\n%s", body)
	}
}

// runForwardImagesUpstream400 drives ForwardImages against a mock API-key
// upstream that answers HTTP 400 with a plain JSON error body.
func runForwardImagesUpstream400(t *testing.T, stream bool) (*httptest.ResponseRecorder, error) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	body := []byte(`{"model":"gpt-image-2","prompt":"draw a cat","size":"999x999"}`)
	if stream {
		body = []byte(`{"model":"gpt-image-2","prompt":"draw a cat","size":"999x999","stream":true}`)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/images/generations", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req

	svc := &OpenAIGatewayService{
		cfg: &config.Config{},
		httpUpstream: &httpUpstreamRecorder{
			resp: &http.Response{
				StatusCode: http.StatusBadRequest,
				Header: http.Header{
					"Content-Type": []string{"application/json"},
					"X-Request-Id": []string{"req_img_400"},
				},
				Body: io.NopCloser(strings.NewReader(
					`{"error":{"message":"Invalid value for 'size'.","type":"invalid_request_error","param":"size","code":"unknown_parameter"}}`,
				)),
			},
		},
	}
	parsed, err := svc.ParseOpenAIImagesRequest(c, body)
	if err != nil {
		t.Fatalf("parse request: %v", err)
	}
	account := &Account{
		ID:       7,
		Name:     "openai-apikey",
		Platform: PlatformOpenAI,
		Type:     AccountTypeAPIKey,
		Credentials: map[string]any{
			"api_key":  "test-api-key",
			"base_url": "https://image-upstream.example/v1",
		},
	}
	_, err = svc.ForwardImages(context.Background(), c, account, body, parsed, "")
	return rec, err
}

// 客户端 stream=true、上游回 HTTP 400 JSON 错误：包装成标准 SSE error
// 事件 + data: [DONE]，Content-Type text/event-stream，状态码保留 400，
// error 的 type/code/param/message 原样保留。
func TestForwardImagesStreamUpstream400WrappedAsSSE(t *testing.T) {
	rec, err := runForwardImagesUpstream400(t, true)
	var upstreamErr *OpenAIImagesUpstreamError
	if !errors.As(err, &upstreamErr) || upstreamErr.StatusCode != http.StatusBadRequest {
		t.Fatalf("want OpenAIImagesUpstreamError 400, got %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want status 400, got %d body:\n%s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("want Content-Type text/event-stream, got %q", ct)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"event: error\n",
		`data: {"type":"error","error":{"type":"invalid_request_error","message":"Invalid value for 'size'.","code":"unknown_parameter","param":"size"}}`,
		"data: [DONE]\n\n",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in:\n%s", want, body)
		}
	}
	if !strings.HasSuffix(body, "data: [DONE]\n\n") {
		t.Fatalf("want body to end with [DONE], got:\n%s", body)
	}
}

// 非流式请求遇上游 HTTP 400：保持原 JSON 错误不变，不包装 SSE。
func TestForwardImagesNonStreamUpstream400KeepsJSON(t *testing.T) {
	rec, err := runForwardImagesUpstream400(t, false)
	var upstreamErr *OpenAIImagesUpstreamError
	if !errors.As(err, &upstreamErr) || upstreamErr.StatusCode != http.StatusBadRequest {
		t.Fatalf("want OpenAIImagesUpstreamError 400, got %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want status 400, got %d body:\n%s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("want Content-Type application/json, got %q", ct)
	}
	body := rec.Body.String()
	if strings.Contains(body, "event:") || strings.Contains(body, "[DONE]") {
		t.Fatalf("non-stream error must stay plain JSON, got:\n%s", body)
	}
	for _, want := range []string{`"type":"invalid_request_error"`, `"code":"unknown_parameter"`, `"param":"size"`, `"message":"Invalid value for 'size'."`} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in:\n%s", want, body)
		}
	}
}

// failover 耗尽后 handler 回写的确定性 400（model_not_found 等）同样按
// 流式标记切换 SSE/JSON，字段不丢。
func TestWriteOpenAIUpstreamClientErrorStreamWrap(t *testing.T) {
	gin.SetMode(gin.TestMode)
	upstreamBody := []byte(`{"error":{"message":"model not found","type":"invalid_request_error","code":"model_not_found","param":"model"}}`)

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/images/generations", nil)
	MarkOpenAIImagesStreamRequest(c)
	WriteOpenAIUpstreamClientError(c, http.StatusBadRequest, upstreamBody, "model not found")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want status 400, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("want Content-Type text/event-stream, got %q", ct)
	}
	body := rec.Body.String()
	for _, want := range []string{"event: error\n", `"code":"model_not_found"`, `"param":"model"`, "data: [DONE]\n\n"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in:\n%s", want, body)
		}
	}

	rec = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/images/generations", nil)
	WriteOpenAIUpstreamClientError(c, http.StatusBadRequest, upstreamBody, "model not found")
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("non-stream want application/json, got %q", ct)
	}
	if strings.Contains(rec.Body.String(), "[DONE]") {
		t.Fatalf("non-stream must stay JSON, got:\n%s", rec.Body.String())
	}
}
