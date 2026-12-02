package gateway_test

import (
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	httptest "net/http/httptest"
	testing "testing"
)

func TestMarkAndGetOpsCyberPolicy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)

	require.Nil(t, svc_gateway.GetOpsCyberPolicy(c), "no mark initially")

	svc_gateway.MarkOpsCyberPolicy(c, svc_gateway.CyberPolicyMark{
		Code:           "cyber_policy",
		Message:        "This request was flagged for cyber policy.",
		Body:           `{"error":{"code":"cyber_policy"}}`,
		UpstreamStatus: 400,
	})

	got := svc_gateway.GetOpsCyberPolicy(c)
	require.NotNil(t, got)
	require.Equal(t, "cyber_policy", got.Code)
	require.Equal(t, 400, got.UpstreamStatus)
}

func TestMarkOpsCyberPolicyFirstWins(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	svc_gateway.MarkOpsCyberPolicy(c, svc_gateway.CyberPolicyMark{Code: "cyber_policy", Message: "first"})
	svc_gateway.MarkOpsCyberPolicy(c, svc_gateway.CyberPolicyMark{Code: "cyber_policy", Message: "second"})
	require.Equal(t, "first", svc_gateway.GetOpsCyberPolicy(c).Message, "first mark wins, later marks ignored")
}

func TestMarkOpsCyberPolicyNilContext(t *testing.T) {
	svc_gateway.MarkOpsCyberPolicy(nil, svc_gateway.CyberPolicyMark{Code: "cyber_policy"})
	require.Nil(t, svc_gateway.GetOpsCyberPolicy(nil))
}

// TestClearOpsCyberPolicy_AllowsRemark verifies F1: after Clear, Get returns nil
// and a subsequent Mark takes effect (per-turn lifecycle in WS connections).
func TestClearOpsCyberPolicy_AllowsRemark(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	svc_gateway.MarkOpsCyberPolicy(c, svc_gateway.CyberPolicyMark{Message: "first", UpstreamStatus: 200})
	require.NotNil(t, svc_gateway.GetOpsCyberPolicy(c))

	svc_gateway.ClearOpsCyberPolicy(c)
	require.Nil(t, svc_gateway.GetOpsCyberPolicy(c), "mark must be invisible after Clear")

	svc_gateway.MarkOpsCyberPolicy(c, svc_gateway.CyberPolicyMark{Message: "second", UpstreamStatus: 400})
	got := svc_gateway.GetOpsCyberPolicy(c)
	require.NotNil(t, got, "re-mark after Clear must take effect")
	require.Equal(t, "second", got.Message)
}

func TestDetectOpenAICyberPolicy(t *testing.T) {
	cases := []struct {
		name    string
		payload string
		hit     bool
		msg     string
	}{
		{"top-level error", `{"error":{"code":"cyber_policy","message":"flagged"}}`, true, "flagged"},
		{"response-wrapped", `{"response":{"error":{"code":"cyber_policy","message":"  bad  "}}}`, true, "bad"},
		{"case-insensitive", `{"error":{"code":"Cyber_Policy"}}`, true, ""},
		{"content_policy not cyber", `{"error":{"code":"content_policy","message":"x"}}`, false, ""},
		{"safety message not cyber", `{"error":{"type":"safety_error","message":"high-risk cyber activity"}}`, false, ""},
		{"empty", ``, false, ""},
		{"upstream_error", `{"error":{"code":"upstream_error"}}`, false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hit, code, msg := svc_gateway.DetectOpenAICyberPolicy([]byte(tc.payload))
			require.Equal(t, tc.hit, hit)
			if tc.hit {
				require.Equal(t, "cyber_policy", code)
				require.Equal(t, tc.msg, msg)
			}
		})
	}
}
