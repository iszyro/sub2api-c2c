package accounttest_test

import (
	context "context"
	svc_accounttest "github.com/Wei-Shaw/sub2api/internal/service/accounttest"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	io "io"
	http "net/http"
	strings "strings"
	testing "testing"
	time "time"
)

// 探测资格：/v1/sub2api/billing 是 key 级端点，全部
// 受支持平台（含国产供应商）的 API-key 账号都可开启探测；OAuth/Bedrock 无静态 Key 仍不合格。
func TestUpstreamBillingProbeIdentityCoversAllAPIKeyPlatforms(t *testing.T) {
	for _, platform := range []string{
		svc_contracts.PlatformOpenAI, svc_contracts.PlatformGrok, svc_contracts.PlatformAnthropic, svc_contracts.PlatformGemini, svc_contracts.PlatformAntigravity,
		svc_contracts.PlatformKimi, svc_contracts.PlatformZhipu, svc_contracts.PlatformDeepseek, svc_contracts.PlatformMiniMax, svc_contracts.PlatformOpenCodeGo,
		svc_contracts.PlatformTypeSafe,
	} {
		require.True(t, svc_contracts.IsUpstreamBillingProbeIdentity(platform, svc_contracts.AccountTypeAPIKey), platform)
		require.True(t, svc_contracts.IsUpstreamBillingProbeAccount(&svc_contracts.Account{Platform: platform, Type: svc_contracts.AccountTypeAPIKey}), platform)
	}
	require.False(t, svc_contracts.IsUpstreamBillingProbeIdentity(svc_contracts.PlatformOpenAI, svc_contracts.AccountTypeOAuth))
	require.False(t, svc_contracts.IsUpstreamBillingProbeIdentity(svc_contracts.PlatformGrok, svc_contracts.AccountTypeOAuth))
	require.False(t, svc_contracts.IsUpstreamBillingProbeIdentity(svc_contracts.PlatformAnthropic, svc_contracts.AccountTypeBedrock))
	require.False(t, svc_contracts.IsUpstreamBillingProbeIdentity("", svc_contracts.AccountTypeAPIKey))
	require.False(t, svc_contracts.IsUpstreamBillingProbeIdentity("future-platform", svc_contracts.AccountTypeAPIKey))
	require.False(t, svc_contracts.IsUpstreamBillingProbeAccount(nil))
}

func TestBuildUpstreamBillingRateSnapshotItemsPreservesAllAPIKeyPlatforms(t *testing.T) {
	makeAccount := func(id int64, platform, accountType string, snapshot any) svc_contracts.Account {
		return svc_contracts.Account{
			ID:       id,
			Platform: platform,
			Type:     accountType,
			Extra:    map[string]any{svc_contracts.UpstreamBillingProbeExtraKey: snapshot},
		}
	}

	accounts := []svc_contracts.Account{
		makeAccount(1, svc_contracts.PlatformOpenAI, svc_contracts.AccountTypeAPIKey, map[string]any{
			"status": "ok",
			"data":   map[string]any{"effective_rate_multiplier": 0.045},
		}),
		makeAccount(2, svc_contracts.PlatformAnthropic, svc_contracts.AccountTypeAPIKey, map[string]any{
			"status": "ok",
			"data":   map[string]any{"effective_rate_multiplier": 0.047},
		}),
		makeAccount(3, svc_contracts.PlatformGemini, svc_contracts.AccountTypeAPIKey, map[string]any{
			"status": "failed",
		}),
		makeAccount(4, svc_contracts.PlatformOpenAI, svc_contracts.AccountTypeOAuth, map[string]any{
			"status": "ok",
		}),
	}

	items := svc_gateway.BuildUpstreamBillingRateSnapshotItems(accounts)
	require.Len(t, items, len(accounts))
	require.Equal(t, int64(1), items[0].AccountID)
	require.NotNil(t, items[0].Snapshot)
	require.NotNil(t, items[1].Snapshot)
	require.NotNil(t, items[2].Snapshot)
	require.Equal(t, 0.045, items[0].Snapshot.Data["effective_rate_multiplier"])
	require.Equal(t, 0.047, items[1].Snapshot.Data["effective_rate_multiplier"])
	require.Equal(t, svc_contracts.UpstreamBillingProbeStatusFailed, items[2].Snapshot.Status)
	require.Nil(t, items[3].Snapshot)
}

func upstreamBillingProbeValidBody() io.ReadCloser {
	return io.NopCloser(strings.NewReader(`{
		"object":"sub2api.key_billing",
		"schema_version":1,
		"billing_scope":"token",
		"group_rate_multiplier":0.02,
		"resolved_rate_multiplier":0.02,
		"peak_rate_enabled":false,
		"effective_rate_multiplier":0.02,
		"observed_at":"2026-07-26T01:00:00Z"
	}`))
}

func TestUpstreamBillingProbeGrokAccountPersistsSnapshot(t *testing.T) {
	account := &svc_contracts.Account{
		ID:          151,
		Platform:    svc_contracts.PlatformGrok,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Concurrency: 2,
		Credentials: map[string]any{
			"api_key":  "sk-grok-relay",
			"base_url": "https://relay.example/v1",
		},
	}
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{account.ID: account}}
	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       upstreamBillingProbeValidBody(),
	}}
	svc := newUpstreamBillingProbeTestService(repo, upstream, &upstreamBillingProbeSettingRepo{})
	fixedNow := time.Date(2026, time.July, 26, 2, 0, 0, 0, time.UTC)
	svc.InternalNow = func() time.Time { return fixedNow }

	snapshot, err := svc.ProbeAccount(context.Background(), account.ID)
	require.NoError(t, err)
	require.Equal(t, svc_contracts.UpstreamBillingProbeStatusOK, snapshot.Status)
	require.Equal(t, 0.02, snapshot.Data["resolved_rate_multiplier"])
	require.Equal(t, "https://relay.example/v1/sub2api/billing", upstream.lastReq.URL.String())
	require.Equal(t, "Bearer sk-grok-relay", upstream.lastReq.Header.Get("Authorization"))
	// 非 OpenAI 平台探测使用默认传输画像。
	require.Equal(t, svc_contracts.HTTPUpstreamProfileDefault, svc_orchestration.HTTPUpstreamProfileFromContext(upstream.lastReq.Context()))

	persisted := svc_contracts.DecodeUpstreamBillingProbeSnapshot(account.Extra)
	require.NotNil(t, persisted)
	require.Equal(t, svc_contracts.UpstreamBillingProbeStatusOK, persisted.Status)
}

// 非 OpenAI 平台没有自定义 base_url 时，上游是各自官方 API，必无
// /v1/sub2api/billing：不发请求，直接落 unsupported。
func TestUpstreamBillingProbeNonOpenAIWithoutBaseURLIsUnsupportedWithoutRequest(t *testing.T) {
	account := &svc_contracts.Account{
		ID:          152,
		Platform:    svc_contracts.PlatformGrok,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Credentials: map[string]any{"api_key": "sk-grok-official"},
	}
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{account.ID: account}}
	upstream := &httpUpstreamRecorder{}
	svc := newUpstreamBillingProbeTestService(repo, upstream, &upstreamBillingProbeSettingRepo{})

	snapshot, err := svc.ProbeAccount(context.Background(), account.ID)
	require.NoError(t, err)
	require.Equal(t, svc_contracts.UpstreamBillingProbeStatusUnsupported, snapshot.Status)
	require.Nil(t, upstream.lastReq)
}

// 前端创建 API-key 账号时会把空 base_url 填成平台官方默认域；官方 API 同样
// 必无 /v1/sub2api/billing，不发请求直接 unsupported。
// 显式端口、DNS 尾点、官方区域子域（前端 Grok 预设含 us-east-1.api.x.ai 等）
// 与跨平台官方域都不能绕过。
func TestUpstreamBillingProbeOfficialAPIBaseURLIsUnsupportedWithoutRequest(t *testing.T) {
	cases := []struct {
		platform string
		baseURL  string
	}{
		{svc_contracts.PlatformAnthropic, "https://api.anthropic.com"},
		{svc_contracts.PlatformAnthropic, "https://api.anthropic.com:443"},
		{svc_contracts.PlatformAnthropic, "https://api.anthropic.com./"},
		{svc_contracts.PlatformAnthropic, "HTTPS://API.ANTHROPIC.COM/"},
		{svc_contracts.PlatformGemini, "https://generativelanguage.googleapis.com"},
		{svc_contracts.PlatformAntigravity, "https://cloudcode-pa.googleapis.com"},
		{svc_contracts.PlatformGrok, "https://api.x.ai/v1"},
		{svc_contracts.PlatformGrok, "https://us-east-1.api.x.ai/v1"},
		{svc_contracts.PlatformGrok, "https://eu-west-1.api.x.ai/v1"},
		{svc_contracts.PlatformGrok, "https://cli-chat-proxy.grok.com/v1"},
		// 跨平台官方域同样必无该端点，一并拦截。
		{svc_contracts.PlatformAnthropic, "https://api.x.ai/v1"},
		{svc_contracts.PlatformGrok, "https://api.openai.com"},
		// Ollama Cloud 是本仓一等支持配置（platform openai/anthropic +
		// base_url https://ollama.com/v1），同为官方 API，不能拿 Key 去空探。
		{svc_contracts.PlatformAnthropic, "https://ollama.com/v1"},
		{svc_contracts.PlatformAnthropic, "https://ollama.com"},
		{svc_contracts.PlatformAnthropic, "https://www.ollama.com/v1"},
		// 国产供应商官方域（含各协议端点）同样是官方 API，创建即开探测也不发请求。
		{svc_contracts.PlatformKimi, "https://api.moonshot.cn/v1"},
		{svc_contracts.PlatformKimi, "https://api.moonshot.cn/anthropic"},
		{svc_contracts.PlatformKimi, "https://api.kimi.com/coding"},
		{svc_contracts.PlatformZhipu, "https://open.bigmodel.cn/api/paas/v4"},
		{svc_contracts.PlatformZhipu, "https://open.bigmodel.cn/api/anthropic"},
		{svc_contracts.PlatformDeepseek, "https://api.deepseek.com"},
		{svc_contracts.PlatformDeepseek, "https://api.deepseek.com/anthropic"},
		{svc_contracts.PlatformOpenCodeGo, "https://opencode.ai/zen/go/v1"},
		{svc_contracts.PlatformOpenCodeGo, "https://opencode.ai/zen/go"},
		{svc_contracts.PlatformTypeSafe, "https://api.typesafe.ai"},
		{svc_contracts.PlatformTypeSafe, "https://api.typesafe.ai/v1"},
	}
	for i, tc := range cases {
		account := &svc_contracts.Account{
			ID:          int64(200 + i),
			Platform:    tc.platform,
			Type:        svc_contracts.AccountTypeAPIKey,
			Status:      svc_contracts.StatusActive,
			Credentials: map[string]any{"api_key": "sk-official", "base_url": tc.baseURL},
		}
		repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{account.ID: account}}
		upstream := &httpUpstreamRecorder{}
		svc := newUpstreamBillingProbeTestService(repo, upstream, &upstreamBillingProbeSettingRepo{})

		snapshot, err := svc.ProbeAccount(context.Background(), account.ID)
		require.NoError(t, err, "%s %s", tc.platform, tc.baseURL)
		require.Equal(t, svc_contracts.UpstreamBillingProbeStatusUnsupported, snapshot.Status, "%s %s", tc.platform, tc.baseURL)
		require.Nil(t, upstream.lastReq, "%s %s", tc.platform, tc.baseURL)
	}
}

// 官方域判定按规范化 host 的根域后缀匹配：端口、尾点、区域子域都拦；
// 自定义中转与相似但不同的域照常探测。
func TestUpstreamBillingProbeOfficialAPIHostMatchingIsNormalized(t *testing.T) {
	require.True(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI(""))
	require.True(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://api.x.ai"))
	require.True(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://api.anthropic.com:8443"))
	require.True(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://us-west-2.api.x.ai/v1"))
	require.True(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://generativelanguage.googleapis.com."))
	require.True(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://x.ai"))
	// openai 官方域在全集内；openai 平台账号不经过本判定（行为级测试钉死照探）。
	require.True(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://api.openai.com"))
	// Ollama Cloud 官方域及其子域（Ollama Cloud 账号的 base_url 允许带 www.）。
	require.True(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://ollama.com/v1"))
	require.True(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://ollama.com:443/v1"))
	require.True(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://www.ollama.com/v1"))
	require.True(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("HTTPS://OLLAMA.COM./v1"))
	// 国产供应商官方域及子域。
	require.True(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://api.moonshot.cn/v1"))
	require.True(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://api.kimi.com/coding/v1"))
	require.True(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://open.bigmodel.cn/api/anthropic"))
	require.True(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://api.deepseek.com/anthropic"))
	require.True(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://opencode.ai/zen/go/v1"))
	require.True(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://opencode.ai/zen/go"))
	require.True(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://api.typesafe.ai"))
	// 相似但不同的注册域不拦：中转完全可能叫 *-x.ai 之外的任何名字。
	require.False(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://relay.example/v1"))
	require.False(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://notx.ai"))
	require.False(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://anthropic.com.evil.example"))
	require.False(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://api.relay-station.example"))
	require.False(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://notollama.com/v1"))
	require.False(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://ollama.com.evil.example/v1"))
	require.False(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://ollama.example/v1"))
	require.False(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://notmoonshot.cn/v1"))
	require.False(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://moonshot.cn.evil.example/v1"))
	require.False(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://kimi.example/v1"))
	require.False(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://nottypesafe.ai"))
	require.False(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://notbigmodel.cn"))
	require.False(t, svc_accounttest.UpstreamBillingProbeTargetIsOfficialAPI("https://deepseek.example.com"))
}

// OpenAI 语义保持不变：无自定义 base 时仍探官方域，且沿用 openai 传输画像。
func TestUpstreamBillingProbeOpenAIDefaultBaseURLPreserved(t *testing.T) {
	account := &svc_contracts.Account{
		ID:          17,
		Platform:    svc_contracts.PlatformOpenAI,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Credentials: map[string]any{"api_key": "sk-openai"},
	}
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{account.ID: account}}
	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       upstreamBillingProbeValidBody(),
	}}
	svc := newUpstreamBillingProbeTestService(repo, upstream, &upstreamBillingProbeSettingRepo{})

	_, err := svc.ProbeAccount(context.Background(), account.ID)
	require.NoError(t, err)
	require.Equal(t, "https://api.openai.com/v1/sub2api/billing", upstream.lastReq.URL.String())
	require.Equal(t, svc_contracts.HTTPUpstreamProfileOpenAI, svc_orchestration.HTTPUpstreamProfileFromContext(upstream.lastReq.Context()))
}

func TestUpstreamBillingProbeSetAccountEnabledAcceptsGrokAPIKey(t *testing.T) {
	grokAPIKey := &svc_contracts.Account{
		ID:          151,
		Platform:    svc_contracts.PlatformGrok,
		Type:        svc_contracts.AccountTypeAPIKey,
		Status:      svc_contracts.StatusActive,
		Credentials: map[string]any{"api_key": "sk", "base_url": "https://relay.example"},
	}
	grokOAuth := &svc_contracts.Account{ID: 152, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth, Status: svc_contracts.StatusActive}
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*svc_contracts.Account{
		grokAPIKey.ID: grokAPIKey,
		grokOAuth.ID:  grokOAuth,
	}}
	svc := newUpstreamBillingProbeTestService(repo, &upstreamBillingProbeHTTPStub{}, &upstreamBillingProbeSettingRepo{})

	require.NoError(t, svc.SetAccountEnabled(context.Background(), grokAPIKey.ID, true))
	require.Equal(t, true, repo.accounts[grokAPIKey.ID].Extra[svc_contracts.UpstreamBillingProbeEnabledExtraKey])

	err := svc.SetAccountEnabled(context.Background(), grokOAuth.ID, true)
	require.ErrorIs(t, err, svc_contracts.ErrUpstreamBillingProbeAccountInvalid)
}

func TestBuildAccountForCreateAcceptsTypeSafeAPIKeyWithProbeEnabled(t *testing.T) {
	enabled := true
	account, err := svc_contracts.BuildAccountForCreate(&svc_contracts.CreateAccountInput{
		Name:         "typesafe",
		Platform:     svc_contracts.PlatformTypeSafe,
		Type:         svc_contracts.AccountTypeAPIKey,
		Credentials:  map[string]any{"api_key": "ts-key", "base_url": "https://api.typesafe.ai"},
		ProbeEnabled: &enabled,
	}, map[string]any{})
	require.NoError(t, err)
	require.Equal(t, true, account.Extra[svc_contracts.UpstreamBillingProbeEnabledExtraKey])
}
