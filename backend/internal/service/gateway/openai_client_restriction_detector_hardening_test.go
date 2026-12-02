package gateway_test

import (
	openai "github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	http "net/http"
	httptest "net/http/httptest"
	testing "testing"
)

func hdrCtx(h map[string]string) *gin.Context {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
	for k, v := range h {
		c.Request.Header.Set(k, v)
	}
	return c
}

func codexOnlyAccount() *svc_contracts.Account {
	return &svc_contracts.Account{Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Extra: map[string]any{"codex_cli_only": true}}
}

func TestDetect_N1_StrictOfficialUA(t *testing.T) {
	det := svc_gateway.NewOpenAICodexClientRestrictionDetector(nil)
	acc := codexOnlyAccount()
	// 构造「中段 codex token」伪装：首段带可解析版本(绕过版本门)，codex_app 在中段。
	// 旧 lax(Contains) 会判为官方 UA → 放行(空策略指纹门开放)；N1 收紧后应判非官方 → NotMatchedUA。
	ua := "x/0.141.0 codex_app/0.141.0"
	r := det.Detect(hdrCtx(map[string]string{"User-Agent": ua}), acc, svc_contracts.CodexRestrictionPolicy{}, nil)
	require.False(t, r.Matched)
	require.Equal(t, svc_gateway.CodexClientRestrictionReasonNotMatchedUA, r.Reason)
}

func TestDetectCodexClientRestriction_NilSettingServiceFailsClosed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	// settingService 缺失（仅测试/误配可达）：账号已开 codex_cli_only、官方 UA、但无 x-codex- 指纹头。
	// 零值 policy 不得让指纹门失败开放——gateway 应回退默认种子指纹信号并拒（MissingEngineFingerprint）。
	s := &svc_gateway.OpenAIGatewayService{}
	r := s.DetectCodexClientRestriction(hdrCtx(map[string]string{"User-Agent": "codex_cli_rs/0.141.0 (x)"}), codexOnlyAccount(), nil)
	require.True(t, r.Enabled)
	require.False(t, r.Matched)
	require.Equal(t, svc_gateway.CodexClientRestrictionReasonMissingEngineFingerprint, r.Reason)
}

func TestDetect_Hardening(t *testing.T) {
	det := svc_gateway.NewOpenAICodexClientRestrictionDetector(nil)
	acc := codexOnlyAccount()
	fp := map[string]string{"x-codex-installation-id": "i1"} // 引擎指纹

	t.Run("黑名单优先于官方身份", func(t *testing.T) {
		pol := svc_contracts.CodexRestrictionPolicy{Blacklist: []openai.AllowedClientEntry{{Originator: "codex_cli_rs"}}}
		h := map[string]string{"User-Agent": "codex_cli_rs/0.141.0 (x)", "originator": "codex_cli_rs", "x-codex-installation-id": "i1"}
		r := det.Detect(hdrCtx(h), acc, pol, nil)
		require.False(t, r.Matched)
		require.Equal(t, svc_gateway.CodexClientRestrictionReasonBlacklisted, r.Reason)
	})

	t.Run("strict 指纹缺失→拒(即便官方 UA)", func(t *testing.T) {
		r := det.Detect(hdrCtx(map[string]string{"User-Agent": "codex_cli_rs/0.141.0 (x)"}), acc, svc_contracts.CodexRestrictionPolicy{EngineFingerprintSignals: openai.DefaultEngineFingerprintSignals}, nil)
		require.False(t, r.Matched)
		require.Equal(t, svc_gateway.CodexClientRestrictionReasonMissingEngineFingerprint, r.Reason)
	})

	t.Run("strict 带指纹→放行", func(t *testing.T) {
		h := map[string]string{"User-Agent": "codex_cli_rs/0.141.0 (x)"}
		for k, v := range fp {
			h[k] = v
		}
		r := det.Detect(hdrCtx(h), acc, svc_contracts.CodexRestrictionPolicy{EngineFingerprintSignals: openai.DefaultEngineFingerprintSignals}, nil)
		require.True(t, r.Matched)
	})

	t.Run("版本过低→拒", func(t *testing.T) {
		h := map[string]string{"User-Agent": "codex_cli_rs/0.130.0 (x)"}
		for k, v := range fp {
			h[k] = v
		}
		r := det.Detect(hdrCtx(h), acc, svc_contracts.CodexRestrictionPolicy{MinCodexVersion: "0.141.0"}, nil)
		require.False(t, r.Matched)
		require.Equal(t, svc_gateway.CodexClientRestrictionReasonVersionTooLow, r.Reason)
	})

	t.Run("白名单 app-server 新 client + 指纹→放行", func(t *testing.T) {
		h := map[string]string{"User-Agent": "opencode/0.141.0 (x)", "originator": "opencode"}
		for k, v := range fp {
			h[k] = v
		}
		pol := svc_contracts.CodexRestrictionPolicy{
			Whitelist:                []openai.AllowedClientEntry{{Originator: "opencode", UAContains: []string{"opencode/"}}},
			EngineFingerprintSignals: openai.DefaultEngineFingerprintSignals,
		}
		r := det.Detect(hdrCtx(h), acc, pol, nil)
		require.True(t, r.Matched)
		require.Equal(t, svc_gateway.CodexClientRestrictionReasonMatchedWhitelistClient, r.Reason)
	})

	t.Run("非 codex 不命中→拒", func(t *testing.T) {
		r := det.Detect(hdrCtx(map[string]string{"User-Agent": "curl/8"}), acc, svc_contracts.CodexRestrictionPolicy{}, nil)
		require.False(t, r.Matched)
		require.Equal(t, svc_gateway.CodexClientRestrictionReasonNotMatchedUA, r.Reason)
	})

	t.Run("版本不可识别→拒(originator 命中但 UA 无版本)", func(t *testing.T) {
		h := map[string]string{"User-Agent": "curl/8.0", "originator": "codex_chatgpt_desktop"}
		for k, v := range fp {
			h[k] = v
		}
		r := det.Detect(hdrCtx(h), acc, svc_contracts.CodexRestrictionPolicy{}, nil)
		require.False(t, r.Matched)
		require.Equal(t, svc_gateway.CodexClientRestrictionReasonVersionUndetectable, r.Reason)
	})

	t.Run("版本过高→拒", func(t *testing.T) {
		h := map[string]string{"User-Agent": "codex_cli_rs/0.200.0 (x)"}
		for k, v := range fp {
			h[k] = v
		}
		r := det.Detect(hdrCtx(h), acc, svc_contracts.CodexRestrictionPolicy{MaxCodexVersion: "0.141.0"}, nil)
		require.False(t, r.Matched)
		require.Equal(t, svc_gateway.CodexClientRestrictionReasonVersionTooHigh, r.Reason)
	})

	t.Run("max 边界(==max)放行", func(t *testing.T) {
		h := map[string]string{"User-Agent": "codex_cli_rs/0.141.0 (x)"}
		for k, v := range fp {
			h[k] = v
		}
		r := det.Detect(hdrCtx(h), acc, svc_contracts.CodexRestrictionPolicy{MaxCodexVersion: "0.141.0"}, nil)
		require.True(t, r.Matched)
	})
}
