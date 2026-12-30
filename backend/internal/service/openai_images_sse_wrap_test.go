package service

import (
	"strings"
	"testing"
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
