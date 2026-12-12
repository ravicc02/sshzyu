//go:build unit

package service

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func mikotoTestAccount() *Account {
	return &Account{ID: 1, Platform: PlatformVideo, Type: AccountTypeAPIKey, Credentials: map[string]any{
		"base_url": "https://api.mikoto.vip/v1", "api_key": "test-key",
		"model_mapping":    map[string]any{"public-video": "seedance-2.0-933"},
		"video_api_config": map[string]any{"default_duration_seconds": 7},
	}}
}

func mikotoTestResponse(contentType, body string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {contentType}}, Body: io.NopCloser(strings.NewReader(body)), ContentLength: int64(len(body))}
}

func TestForwardMikotoVideoAPICreate(t *testing.T) {
	for _, tc := range []struct {
		name, fields, want string
		duration           int
		hasReferences      bool
	}{
		{"文档字段", `,"duration":5,"ratio":"9:16","resolution":"720p","images":[],"audios":["https://files.example.com/a.mp3"],"generate_audio":false`,
			`,"duration":5,"ratio":"9:16","resolution":"720p","images":[],"audios":["https://files.example.com/a.mp3"],"generate_audio":false`, 5, true},
		{"旧字段", `,"seconds":"6","aspect_ratio":"16:9","image_urls":["https://files.example.com/first.png","https://files.example.com/last.png"],"video_urls":["https://files.example.com/v.mp4"]`,
			`,"duration":6,"ratio":"16:9","images":["https://files.example.com/first.png","https://files.example.com/last.png"],"videos":["https://files.example.com/v.mp4"]`, 6, true},
		{"缺省时长", `,"images":[],"generate_audio":true`, `,"duration":7,"images":[],"generate_audio":true`, 7, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			upstream := &httpUpstreamRecorder{resp: mikotoTestResponse("application/json", `{"id":"legacy","task_id":"vid_task","data":{"status":"queued"}}`)}
			svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/videos/generations", nil)
			body := []byte(`{"model":"public-video","prompt":"test"` + tc.fields + `}`)
			result, err := svc.ForwardVideoAPI(t.Context(), c, mikotoTestAccount(), VideoAPIEndpointCreate, "", body, "application/json")
			require.NoError(t, err)
			require.Len(t, upstream.requests, 1)
			require.Equal(t, "https://api.mikoto.vip/v1/videos", upstream.lastReq.URL.String())
			require.Equal(t, "Bearer test-key", upstream.lastReq.Header.Get("Authorization"))
			require.JSONEq(t, `{"model":"seedance-2.0-933","prompt":"test"`+tc.want+`}`, string(upstream.lastBody))
			require.Equal(t, "vid_task", result.ResponseID)
			require.Equal(t, "public-video", result.BillingModel)
			require.Equal(t, tc.duration, result.VideoDurationSeconds)
			require.Equal(t, tc.hasReferences, result.HasReferenceVideo)
		})
	}
}

func TestMikotoVideoAPIFollowsBusinessStatus(t *testing.T) {
	const url = "https://files.example.com/out.mp4?signature=x%2By"
	for _, tc := range []struct {
		name, response string
		count          int
	}{
		{"生成中", `{"status":"completed","data":{"status":"in_progress","result":{"video_url":"` + url + `"}}}`, 0},
		{"失败", `{"data":{"status":"failed","result":{"video_url":"` + url + `"}}}`, 0},
		{"尚无成品", `{"data":{"status":"completed"}}`, 0},
		{"已完成", `{"model":"vid_task","data":{"status":"completed","result":{"video_url":"` + url + `"}}}`, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			upstream := &httpUpstreamRecorder{resp: mikotoTestResponse("application/json", tc.response)}
			svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodGet, "/v1/tasks/vid_task", nil)
			result, err := svc.ForwardVideoAPI(t.Context(), c, mikotoTestAccount(), VideoAPIEndpointStatus, "vid_task", nil, "")
			require.NoError(t, err)
			require.Len(t, upstream.requests, 1)
			require.Equal(t, "/v1/videos/vid_task", upstream.lastReq.URL.Path)
			require.Equal(t, tc.count, result.VideoCount)
			require.Empty(t, result.BillingModel)
			require.JSONEq(t, tc.response, rec.Body.String())
		})
	}
}

func TestMikotoVideoAPIContentDoesNotSendCredentials(t *testing.T) {
	const url = "https://api.mikoto.vip/media/out.mp4?signature=x%2By"
	response := `{"data":{"status":"completed","result":{"video_url":"` + url + `"}}}`
	upstream := &httpUpstreamRecorder{responses: []*http.Response{
		mikotoTestResponse("application/json", response), mikotoTestResponse("video/mp4", "video-bytes"),
	}}
	svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/videos/vid_task/content", nil)
	result, err := svc.ForwardVideoAPI(t.Context(), c, mikotoTestAccount(), VideoAPIEndpointContent, "vid_task", nil, "")
	require.NoError(t, err)
	require.Len(t, upstream.requests, 2)
	require.Equal(t, "Bearer test-key", upstream.requests[0].Header.Get("Authorization"))
	require.True(t, HTTPUpstreamRedirectsDisabled(upstream.requests[0].Context()))
	require.Equal(t, url, upstream.requests[1].URL.String())
	require.Empty(t, upstream.requests[1].Header.Get("Authorization"))
	require.True(t, HTTPUpstreamPublicHostsOnly(upstream.requests[1].Context()))
	require.Equal(t, "video-bytes", rec.Body.String())
	require.Equal(t, 1, result.VideoCount)
}

func TestMikotoVideoAPIRejectsInvalidFieldsBeforeForwarding(t *testing.T) {
	for _, tc := range []struct{ fields, message string }{
		{`,"duration":2.5`, "duration must be a positive integer"},
		{`,"seconds":4,"duration":5`, "seconds and duration must match"},
		{`,"videos":"https://files.example.com/v.mp4"`, "videos must be an array"},
		{`,"images":["local.png"]`, "images must contain direct HTTP or HTTPS"},
		{`,"generate_audio":"true"`, "generate_audio must be a boolean"},
	} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/videos", nil)
		upstream := &httpUpstreamRecorder{}
		svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
		body := []byte(`{"model":"public-video","prompt":"test"` + tc.fields + `}`)
		_, err := svc.ForwardVideoAPI(t.Context(), c, mikotoTestAccount(), VideoAPIEndpointCreate, "", body, "application/json")
		require.ErrorAs(t, err, new(*GrokMediaInputValidationError))
		require.ErrorContains(t, err, tc.message)
		require.Empty(t, upstream.requests)
	}
}

func TestVideoAPIPerRequestPriceDoesNotMultiplyByDuration(t *testing.T) {
	const model = "seedance-2.0-fast-903"
	groupID, unitPrice := int64(1), 2.0
	billing := NewBillingService(&config.Config{}, nil)
	svc := &OpenAIGatewayService{billingService: billing, resolver: NewModelPricingResolver(nil, billing)}
	key := &APIKey{GroupID: &groupID, Group: &Group{
		ID: groupID, Platform: PlatformVideo,
		ModelPricing: []ChannelModelPricing{{Platform: PlatformVideo, Models: []string{model}, BillingMode: BillingModePerRequest, PerRequestPrice: &unitPrice}},
	}}
	for _, duration := range []int{5, 10} {
		cost := svc.calculateOpenAIVideoCost(t.Context(), model, key, &OpenAIForwardResult{
			VideoCount: 1, VideoDurationSeconds: duration, VideoResolution: "720p",
		}, 1)
		require.InDelta(t, unitPrice, cost.ActualCost, 1e-9)
	}
}

func TestVideoAPILegacyProviderKeepsDefaults(t *testing.T) {
	account := mikotoTestAccount()
	account.Credentials["base_url"] = "https://legacy.example/v1"
	upstream := &httpUpstreamRecorder{resp: mikotoTestResponse("application/json", `{"id":"task"}`)}
	svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/videos", nil)
	_, err := svc.ForwardVideoAPI(t.Context(), c, account, VideoAPIEndpointCreate, "", []byte(`{"model":"public-video","prompt":"test","aspect_ratio":"16:9"}`), "application/json")
	require.NoError(t, err)
	require.Equal(t, int64(7), gjson.GetBytes(upstream.lastBody, "seconds").Int())
	require.Equal(t, "720p", gjson.GetBytes(upstream.lastBody, "resolution").String())
	require.Equal(t, "16:9", gjson.GetBytes(upstream.lastBody, "aspect_ratio").String())
	require.False(t, gjson.GetBytes(upstream.lastBody, "duration").Exists())
}
