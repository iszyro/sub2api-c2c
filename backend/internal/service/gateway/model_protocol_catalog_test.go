//go:build unit

package gateway_test

import (
	context "context"
	errors "errors"
	fmt "fmt"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	gjson "github.com/tidwall/gjson"
	http "net/http"
	strings "strings"
	sync "sync"
	atomic "sync/atomic"
	testing "testing"
	synctest "testing/synctest"
	time "time"
)

// 取自 https://api.commandcode.ai/provider/v1/models 的片段（2026-09-26）。
const commandCodeModelsSample = `{"object":"list","data":[
	{"id":"claude-sonnet-4-6","supported_endpoints":["/messages"]},
	{"id":"gpt-5.5","supported_endpoints":["/chat/completions","/responses"]},
	{"id":"deepseek/deepseek-v4-flash","supported_endpoints":["/chat/completions","/responses"]},
	{"id":"deepseek/deepseek-v4-flash-fast","supported_endpoints":["/chat/completions"]},
	{"id":"zai-org/GLM-5.3","supported_endpoints":["/chat/completions","/responses"]},
	{"id":"typesafe/jev","supported_endpoints":["/systemone"]},
	{"id":"no-endpoints"}
]}`

func TestParseModelProtocolCatalog(t *testing.T) {
	models, err := svc_gateway.ParseModelProtocolCatalog([]byte(commandCodeModelsSample))
	require.NoError(t, err)
	require.Equal(t, map[string][]string{
		"claude-sonnet-4-6":               {svc_contracts.APIProtocolAnthropic},
		"gpt-5.5":                         {svc_contracts.APIProtocolChatCompletions, svc_contracts.APIProtocolResponses},
		"deepseek/deepseek-v4-flash":      {svc_contracts.APIProtocolChatCompletions, svc_contracts.APIProtocolResponses},
		"deepseek/deepseek-v4-flash-fast": {svc_contracts.APIProtocolChatCompletions},
		"zai-org/glm-5.3":                 {svc_contracts.APIProtocolChatCompletions, svc_contracts.APIProtocolResponses},
	}, models)

	_, err = svc_gateway.ParseModelProtocolCatalog([]byte(`{"data":[{"id":"gpt-5"},{"id":"glm-5"}]}`))
	require.Error(t, err, "a plain /models without supported_endpoints is not a protocol catalog")
}

func TestModelProtocolCatalogLookupRefreshesInBackground(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var catalog svc_gateway.ModelProtocolCatalog
		const key = "https://catalog.example/v1/models"
		now := time.Now()
		models, err := svc_gateway.ParseModelProtocolCatalog([]byte(commandCodeModelsSample))
		require.NoError(t, err)
		catalog.InternalStore(key, models, nil, now)
		var refreshes atomic.Int32
		refresh := func() { refreshes.Add(1) }

		require.Equal(t, []string{svc_contracts.APIProtocolChatCompletions, svc_contracts.APIProtocolResponses}, catalog.Lookup(t.Context(), key, "ZAI-ORG/GLM-5.3", now, refresh))
		require.Nil(t, catalog.Lookup(t.Context(), key, "unknown-model", now, refresh))
		require.Zero(t, refreshes.Load())

		// A stale catalog is returned immediately while one refresh runs in the background.
		time.Sleep(svc_gateway.ModelProtocolCatalogTTL) // synctest advances virtual time.
		later := time.Now()
		require.NotNil(t, catalog.Lookup(t.Context(), key, "gpt-5.5", later, refresh))
		require.Equal(t, later, time.Now(), "a stale result must not wait for refresh")
		synctest.Wait()
		require.EqualValues(t, 1, refreshes.Load())
		require.NotNil(t, catalog.Lookup(t.Context(), key, "gpt-5.5", later, refresh))
		require.EqualValues(t, 1, refreshes.Load(), "concurrent stale reads share one refresh")
		catalog.InternalStore(key, nil, errors.New("boom"), later)
		require.NotNil(t, catalog.Lookup(t.Context(), key, "gpt-5.5", later.Add(time.Minute), refresh))
		require.EqualValues(t, 1, refreshes.Load(), "failure backoff preserves the old catalog")
		require.NotNil(t, catalog.Lookup(t.Context(), key, "gpt-5.5", later.Add(svc_gateway.ModelProtocolCatalogRetryBackoff), refresh))
		synctest.Wait()
		require.EqualValues(t, 2, refreshes.Load())
	})
}

func TestModelProtocolCatalogFirstLoadSharesWaitDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var catalog svc_gateway.ModelProtocolCatalog
		const key = "https://catalog.example/v1/models"
		models := map[string][]string{"gpt-5.5": {svc_contracts.APIProtocolResponses}}
		release := make(chan struct{})
		var refreshes atomic.Int32
		refresh := func() {
			refreshes.Add(1)
			<-release
			catalog.InternalStore(key, models, nil, time.Now())
		}
		type result struct {
			protocols []string
			elapsed   time.Duration
		}
		first, second := make(chan result, 1), make(chan result, 1)
		lookup := func(done chan<- result) {
			start := time.Now()
			protocols := catalog.Lookup(t.Context(), key, "gpt-5.5", start, refresh)
			done <- result{protocols, time.Since(start)}
		}
		start := time.Now()
		go lookup(first)
		synctest.Wait()
		time.Sleep(svc_gateway.ModelProtocolCatalogFirstLoadWait / 2) // Virtual time only.
		go lookup(second)
		synctest.Wait()
		time.Sleep(svc_gateway.ModelProtocolCatalogFirstLoadWait / 2)
		synctest.Wait()

		r1, r2 := <-first, <-second
		require.Nil(t, r1.protocols)
		require.Nil(t, r2.protocols)
		require.Equal(t, svc_gateway.ModelProtocolCatalogFirstLoadWait, r1.elapsed)
		require.Equal(t, svc_gateway.ModelProtocolCatalogFirstLoadWait/2, r2.elapsed, "a later caller waits only for the remaining shared window")
		require.Equal(t, svc_gateway.ModelProtocolCatalogFirstLoadWait, time.Since(start))
		require.Nil(t, catalog.Lookup(t.Context(), key, "gpt-5.5", time.Now(), refresh))
		require.Equal(t, svc_gateway.ModelProtocolCatalogFirstLoadWait, time.Since(start), "later calls fall back immediately while the same refresh continues")
		require.EqualValues(t, 1, refreshes.Load())

		close(release)
		synctest.Wait()
		require.Equal(t, models["gpt-5.5"], catalog.Lookup(t.Context(), key, "gpt-5.5", time.Now(), refresh), "a late successful refresh still populates the cache")
	})
}

func TestModelProtocolCatalogFirstLoadWaitsForRefresh(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const key = "https://catalog.example/v1/models"
		models, err := svc_gateway.ParseModelProtocolCatalog([]byte(commandCodeModelsSample))
		require.NoError(t, err)
		var loaded svc_gateway.ModelProtocolCatalog
		release := make(chan struct{})
		result := make(chan []string, 1)
		go func() {
			result <- loaded.Lookup(t.Context(), key, "gpt-5.5", time.Now(), func() {
				<-release
				loaded.InternalStore(key, models, nil, time.Now())
			})
		}()
		synctest.Wait()
		close(release)
		synctest.Wait()
		require.Equal(t, []string{svc_contracts.APIProtocolChatCompletions, svc_contracts.APIProtocolResponses}, <-result)

		var failing svc_gateway.ModelProtocolCatalog
		var refreshes atomic.Int32
		refresh := func() {
			refreshes.Add(1)
			failing.InternalStore(key, nil, errors.New("boom"), time.Now())
		}
		start := time.Now()
		require.Nil(t, failing.Lookup(t.Context(), key, "gpt-5.5", start, refresh))
		require.Nil(t, failing.Lookup(t.Context(), key, "gpt-5.5", start.Add(time.Minute), refresh))
		require.Equal(t, start, time.Now(), "a failed first load and its backoff must not hold requests")
		require.EqualValues(t, 1, refreshes.Load())
	})
}

func TestModelProtocolCatalogFirstLoadWaitRespondsToCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var catalog svc_gateway.ModelProtocolCatalog
		const key = "https://catalog.example/v1/models"
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		release := make(chan struct{})
		models := map[string][]string{"gpt-5.5": {svc_contracts.APIProtocolResponses}}
		result := make(chan []string, 1)
		start := time.Now()
		go func() {
			result <- catalog.Lookup(ctx, key, "gpt-5.5", start, func() {
				<-release
				catalog.InternalStore(key, models, nil, time.Now())
			})
		}()
		synctest.Wait()
		cancel()
		synctest.Wait()
		require.Nil(t, <-result)
		require.Equal(t, start, time.Now(), "cancellation releases the caller without waiting for the cold-start deadline")

		// The caller's cancellation must not cancel the background refresh for future requests.
		close(release)
		synctest.Wait()
		require.Equal(t, models["gpt-5.5"], catalog.Lookup(t.Context(), key, "gpt-5.5", time.Now(), nil))
	})
}

// 官方默认地址和自定义上游均按账号隔离；请求头与转发一致。
func TestModelProtocolCatalogKeyAndHeaders(t *testing.T) {
	official := commandCodeTestAccount(21)
	base := official.GetCNProtocolBaseURL(svc_contracts.APIProtocolChatCompletions)
	url := svc_contracts.BuildOpenAIModelsURL(base)
	require.Equal(t, "https://api.commandcode.ai/provider/v1/models", url)
	require.Equal(t, url+"#account=21", svc_gateway.ModelProtocolCatalogKey(official, url))
	require.Equal(t, url+"#account=22", svc_gateway.ModelProtocolCatalogKey(commandCodeTestAccount(22), url))

	headers := svc_gateway.ModelProtocolCatalogHeaders(official, url)
	require.Equal(t, "Bearer user_test_key", headers.Get("Authorization"))
	require.Equal(t, svc_contracts.CodexCanonicalUserAgent(), headers.Get("User-Agent"), "official host gets the canonical UA like forwarding")

	custom := commandCodeTestAccount(23)
	custom.Credentials["api_base_urls"] = map[string]any{svc_contracts.APIProtocolChatCompletions: "https://relay.example/v1"}
	custom.Credentials["header_override_enabled"] = true
	custom.Credentials["header_overrides"] = map[string]any{"X-Tenant": "t-1"}
	customBase := custom.GetCNProtocolBaseURL(svc_contracts.APIProtocolChatCompletions)
	customURL := svc_contracts.BuildOpenAIModelsURL(customBase)
	require.Equal(t, customURL+"#account=23", svc_gateway.ModelProtocolCatalogKey(custom, customURL))
	headers = svc_gateway.ModelProtocolCatalogHeaders(custom, customURL)
	require.Equal(t, "t-1", svc_gateway.GetHeaderRaw(headers, "x-tenant"))
	require.Empty(t, headers.Get("User-Agent"))
}

type modelCatalogAccountUpstream struct {
	svc_contracts.HTTPUpstream
	mu            sync.Mutex
	requests      []*http.Request
	failureStatus int
	failureErr    error
}

func (u *modelCatalogAccountUpstream) Do(req *http.Request, _ string, _ int64, _ int) (*http.Response, error) {
	u.mu.Lock()
	u.requests = append(u.requests, req)
	u.mu.Unlock()
	if req.Header.Get("Authorization") == "Bearer invalid-key" {
		if u.failureErr != nil {
			return nil, u.failureErr
		}
		return newJSONResponse(u.failureStatus, `{"error":"invalid credentials"}`), nil
	}
	endpoint := "/chat/completions"
	if svc_gateway.GetHeaderRaw(req.Header, "x-tenant") == "responses-tenant" {
		endpoint = "/responses"
	}
	return newJSONResponse(http.StatusOK, fmt.Sprintf(`{"data":[{"id":"vendor/model","supported_endpoints":[%q]}]}`, endpoint)), nil
}

func TestModelProtocolCatalogOfficialAccountsAreIsolated(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		err    error
	}{
		{name: "unauthorized", status: http.StatusUnauthorized},
		{name: "forbidden", status: http.StatusForbidden},
		{name: "transport", err: errors.New("upstream connection failed")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			upstream := &modelCatalogAccountUpstream{failureStatus: tc.status, failureErr: tc.err}
			svc := &svc_gateway.OpenAIGatewayService{Cfg: rawChatCompletionsTestConfig(), HttpUpstream: upstream}
			id := time.Now().UnixNano()
			bad, chat, responses := commandCodeTestAccount(id), commandCodeTestAccount(id+1), commandCodeTestAccount(id+2)
			bad.Credentials["api_key"] = "invalid-key"
			responses.Credentials["header_override_enabled"] = true
			responses.Credentials["header_overrides"] = map[string]any{"X-Tenant": "responses-tenant"}
			url := svc_contracts.BuildOpenAIModelsURL(bad.GetCNProtocolBaseURL(svc_contracts.APIProtocolChatCompletions))
			t.Cleanup(func() {
				svc_gateway.UpstreamModelProtocols.Mu.Lock()
				defer svc_gateway.UpstreamModelProtocols.Mu.Unlock()
				for _, account := range []*svc_contracts.Account{bad, chat, responses} {
					delete(svc_gateway.UpstreamModelProtocols.Entries, svc_gateway.ModelProtocolCatalogKey(account, url))
				}
			})

			require.Nil(t, svc.ModelCatalogProtocols(t.Context(), bad, "vendor/model"))
			require.Equal(t, svc_contracts.APIProtocolChatCompletions, svc.ResolveUpstreamProtocolFor(t.Context(), chat, svc_contracts.APIProtocolResponses, "vendor/model"), "a healthy account fetches its own catalog despite another account's backoff")
			require.Equal(t, svc_contracts.APIProtocolResponses, svc.ResolveUpstreamProtocolFor(t.Context(), responses, svc_contracts.APIProtocolChatCompletions, "vendor/model"), "successful catalogs stay isolated when headers select different tenants")
			require.Equal(t, []string{svc_contracts.APIProtocolChatCompletions}, svc.ModelCatalogProtocols(t.Context(), chat, "vendor/model"))
			require.Nil(t, svc.ModelCatalogProtocols(t.Context(), bad, "vendor/model"))
			upstream.mu.Lock()
			defer upstream.mu.Unlock()
			require.Len(t, upstream.requests, 3, "each healthy account fetches once; the failed account remains in its own backoff")
			for _, req := range upstream.requests {
				require.Equal(t, url, req.URL.String(), "all accounts use the same official model-list URL")
			}
		})
	}
}

func TestCommandCodeModelProtocolSetUsesCatalog(t *testing.T) {
	account := commandCodeTestAccount(11)
	both := []string{svc_contracts.APIProtocolChatCompletions, svc_contracts.APIProtocolResponses}

	// 目录声明两种协议：入站同协议直通；Anthropic 入站走首选（内置规则没有命中时为 Chat Completions）。
	require.Equal(t, svc_contracts.APIProtocolResponses, svc_gateway.ResolveUpstreamProtocol(account, svc_contracts.APIProtocolResponses, "deepseek/deepseek-v4-flash", both))
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, svc_gateway.ResolveUpstreamProtocol(account, svc_contracts.APIProtocolChatCompletions, "deepseek/deepseek-v4-flash", both))
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, svc_gateway.ResolveUpstreamProtocol(account, svc_contracts.APIProtocolAnthropic, "deepseek/deepseek-v4-flash", both))
	// GPT 的首选沿用内置规则（Responses）。
	require.Equal(t, svc_contracts.APIProtocolResponses, svc_gateway.ResolveUpstreamProtocol(account, svc_contracts.APIProtocolAnthropic, "gpt-5.5", both))
	// 目录只声明 Chat Completions：Responses 入站也转换到 Chat Completions。
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, svc_gateway.ResolveUpstreamProtocol(account, svc_contracts.APIProtocolResponses, "deepseek/deepseek-v4-flash-fast", []string{svc_contracts.APIProtocolChatCompletions}))
	require.Equal(t, svc_contracts.APIProtocolAnthropic, svc_gateway.ResolveUpstreamProtocol(account, svc_contracts.APIProtocolResponses, "claude-sonnet-4-6", []string{svc_contracts.APIProtocolAnthropic}))

	// 账号规则命中时优先于目录；已配置但未命中时仍使用目录。
	account.Credentials["protocol_rules"] = []any{map[string]any{"pattern": "deepseek/*", "protocol": svc_contracts.APIProtocolChatCompletions}}
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, svc_gateway.ResolveUpstreamProtocol(account, svc_contracts.APIProtocolResponses, "deepseek/deepseek-v4-flash", both))
	require.Equal(t, svc_contracts.APIProtocolResponses, svc_gateway.ResolveUpstreamProtocol(account, svc_contracts.APIProtocolResponses, "zai-org/glm-5.3", both))

	// 显式协议优先于一切。
	account.Credentials["api_protocol"] = svc_contracts.APIProtocolChatCompletions
	require.Equal(t, svc_contracts.APIProtocolChatCompletions, svc_gateway.ResolveUpstreamProtocol(account, svc_contracts.APIProtocolResponses, "zai-org/glm-5.3", both))
}

func TestProtocolRulesWithProtocolSets(t *testing.T) {
	credentials := map[string]any{"protocol_rules": []any{
		map[string]any{"pattern": " GPT-* ", "protocol": svc_contracts.APIProtocolResponses, "protocols": []any{svc_contracts.APIProtocolChatCompletions, svc_contracts.APIProtocolResponses, svc_contracts.APIProtocolChatCompletions}},
		map[string]any{"pattern": "qwen*", "protocols": []any{svc_contracts.APIProtocolAnthropic}},
		map[string]any{"pattern": "glm-*", "protocol": svc_contracts.APIProtocolChatCompletions},
	}}
	require.NoError(t, svc_administration.NormalizeProtocolRulesCredentials(credentials))
	require.Equal(t, []any{
		map[string]any{"pattern": "gpt-*", "protocol": svc_contracts.APIProtocolResponses, "protocols": []any{svc_contracts.APIProtocolResponses, svc_contracts.APIProtocolChatCompletions}},
		map[string]any{"pattern": "qwen*", "protocol": svc_contracts.APIProtocolAnthropic},
		map[string]any{"pattern": "glm-*", "protocol": svc_contracts.APIProtocolChatCompletions},
	}, credentials["protocol_rules"])

	bad := map[string]any{"protocol_rules": []any{map[string]any{"pattern": "gpt-*", "protocols": []any{"responses", "bogus"}}}}
	require.Error(t, svc_administration.NormalizeProtocolRulesCredentials(bad))

	// 单一协议规则（OpenCode）不受影响：与入站无关。
	openCode := &svc_contracts.Account{Platform: svc_contracts.PlatformOpenCodeGo, Type: svc_contracts.AccountTypeAPIKey, Credentials: map[string]any{"api_key": "k"}}
	for _, inbound := range []string{svc_contracts.APIProtocolChatCompletions, svc_contracts.APIProtocolResponses, svc_contracts.APIProtocolAnthropic} {
		require.Equal(t, svc_contracts.APIProtocolResponses, svc_gateway.ResolveUpstreamProtocol(openCode, inbound, "gpt-5.5", nil), inbound)
		require.Equal(t, svc_contracts.APIProtocolChatCompletions, svc_gateway.ResolveUpstreamProtocol(openCode, inbound, "glm-5.3", nil), inbound)
	}
}

// 经真实入口验证：目录声明模型支持入站协议时原样直通，不做协议转换。
func TestCommandCodeGatewayPassesThroughCatalogProtocols(t *testing.T) {
	type observation struct {
		url  string
		body []byte
	}
	forward := func(t *testing.T, ingress routingMatrixIngress, model string, catalog map[string][]string) observation {
		t.Helper()
		base := fmt.Sprintf("http://cc-%s-%d.example", strings.ReplaceAll(t.Name(), "/", "-"), time.Now().UnixNano())
		account := commandCodeTestAccount(12)
		account.Credentials["api_base_urls"] = map[string]any{
			svc_contracts.APIProtocolChatCompletions: base + "/provider/v1",
			svc_contracts.APIProtocolResponses:       base + "/provider/v1",
			svc_contracts.APIProtocolAnthropic:       base + "/provider",
		}
		url := svc_contracts.BuildOpenAIModelsURL(base + "/provider/v1")
		key := svc_gateway.ModelProtocolCatalogKey(account, url)
		if catalog != nil {
			svc_gateway.UpstreamModelProtocols.InternalStore(key, catalog, nil, time.Now())
		} else {
			// 目录不可用（退避中）：不触发刷新，回落内置规则。
			svc_gateway.UpstreamModelProtocols.InternalStore(key, nil, errors.New("unavailable"), time.Now())
		}
		upstream := &httpUpstreamRecorder{err: errors.New("stop after capture")}
		svc := &svc_gateway.OpenAIGatewayService{Cfg: rawChatCompletionsTestConfig(), HttpUpstream: upstream}
		body := routingMatrixCase{ingress: ingress, model: model}.body()
		_ = ingress.forward(svc, adaptiveProtocolTestContext(ingress.path, body), account, body)
		require.NotEmpty(t, upstream.requests)
		return observation{url: upstream.requests[len(upstream.requests)-1].URL.String(), body: upstream.lastBody}
	}
	ingresses := map[string]routingMatrixIngress{}
	for _, ingress := range routingMatrixIngresses() {
		ingresses[ingress.name] = ingress
	}
	catalog := map[string][]string{
		"deepseek/deepseek-v4-flash":      {svc_contracts.APIProtocolChatCompletions, svc_contracts.APIProtocolResponses},
		"deepseek/deepseek-v4-flash-fast": {svc_contracts.APIProtocolChatCompletions},
		"gpt-5.5":                         {svc_contracts.APIProtocolChatCompletions, svc_contracts.APIProtocolResponses},
	}

	obs := forward(t, ingresses["responses"], "deepseek/deepseek-v4-flash", catalog)
	require.True(t, strings.HasSuffix(obs.url, "/provider/v1/responses"), obs.url)
	require.True(t, gjson.GetBytes(obs.body, "input").Exists(), "Responses body passes through unconverted")

	obs = forward(t, ingresses["responses"], "deepseek/deepseek-v4-flash", nil)
	require.True(t, strings.HasSuffix(obs.url, "/provider/v1/chat/completions"), obs.url)
	require.True(t, gjson.GetBytes(obs.body, "messages").Exists())

	obs = forward(t, ingresses["responses"], "deepseek/deepseek-v4-flash-fast", catalog)
	require.True(t, strings.HasSuffix(obs.url, "/provider/v1/chat/completions"), obs.url)

	obs = forward(t, ingresses["chat"], "gpt-5.5", catalog)
	require.True(t, strings.HasSuffix(obs.url, "/provider/v1/chat/completions"), obs.url)
	require.True(t, gjson.GetBytes(obs.body, "messages").Exists(), "Chat body passes through unconverted")
}

// 目录缺失时网关拉取目录，首个请求即按目录分流；自定义上游按账号各自拉取，并带上
// 账号的请求头覆写。
func TestCommandCodeGatewayFetchesModelCatalog(t *testing.T) {
	base := fmt.Sprintf("http://cc-fetch-%d.example/provider/v1", time.Now().UnixNano())
	newAccount := func(id int64) *svc_contracts.Account {
		account := commandCodeTestAccount(id)
		account.Credentials["api_base_urls"] = map[string]any{
			svc_contracts.APIProtocolChatCompletions: base,
			svc_contracts.APIProtocolResponses:       base,
			svc_contracts.APIProtocolAnthropic:       strings.TrimSuffix(base, "/v1"),
		}
		account.Credentials["header_override_enabled"] = true
		account.Credentials["header_overrides"] = map[string]any{"X-Tenant": fmt.Sprintf("t-%d", id)}
		return account
	}
	upstream := &commandCodeAlphaUpstream{responses: map[string]commandCodeAlphaResponse{
		"/provider/v1/models": {status: 200, body: commandCodeModelsSample},
	}}
	svc := &svc_gateway.OpenAIGatewayService{Cfg: rawChatCompletionsTestConfig(), HttpUpstream: upstream}
	both := []string{svc_contracts.APIProtocolChatCompletions, svc_contracts.APIProtocolResponses}

	first, second := newAccount(13), newAccount(14)
	require.Equal(t, both, svc.ModelCatalogProtocols(t.Context(), first, "deepseek/deepseek-v4-flash"))
	require.Equal(t, both, svc.ModelCatalogProtocols(t.Context(), first, "deepseek/deepseek-v4-flash"))
	require.Equal(t, both, svc.ModelCatalogProtocols(t.Context(), second, "deepseek/deepseek-v4-flash"))

	upstream.mu.Lock()
	defer upstream.mu.Unlock()
	require.Len(t, upstream.requests, 2, "one fetch per account on a custom upstream")
	for i, account := range []*svc_contracts.Account{first, second} {
		req := upstream.requests[i]
		require.Equal(t, "/provider/v1/models", req.URL.Path)
		require.Equal(t, "Bearer user_test_key", req.Header.Get("Authorization"))
		require.Equal(t, fmt.Sprintf("t-%d", account.ID), svc_gateway.GetHeaderRaw(req.Header, "x-tenant"))
	}
}
