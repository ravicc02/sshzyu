package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
