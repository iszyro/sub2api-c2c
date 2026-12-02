package integrations_test

import (
	context "context"
	tlsfingerprint "github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_integrations "github.com/Wei-Shaw/sub2api/internal/service/integrations"
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
	io "io"
	http "net/http"
	strings "strings"
	testing "testing"
)

type pluginRoutingHTTPUpstream struct {
	doCalls        int
	doWithTLSCalls int
}

func (u *pluginRoutingHTTPUpstream) Do(*http.Request, string, int64, int) (*http.Response, error) {
	u.doCalls++
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader("legacy")),
	}, nil
}

func (u *pluginRoutingHTTPUpstream) DoWithTLS(
	request *http.Request,
	proxyURL string,
	accountID int64,
	accountConcurrency int,
	_ *tlsfingerprint.Profile,
) (*http.Response, error) {
	u.doWithTLSCalls++
	return u.Do(request, proxyURL, accountID, accountConcurrency)
}

func TestPluginManagerRoutingDoesNotTouchAPIKeyOrOtherProviders(t *testing.T) {
	manager := &svc_integrations.PluginManager{}
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://example.com/v1/responses", nil)
	require.NoError(t, err)

	accounts := []*svc_contracts.Account{
		{ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey},
		{ID: 2, Platform: svc_contracts.PlatformAnthropic, Type: svc_contracts.AccountTypeOAuth},
		{ID: 3, Platform: svc_contracts.PlatformGemini, Type: svc_contracts.AccountTypeOAuth},
	}
	for _, account := range accounts {
		response, handled, routeErr := manager.RoundTripOpenAIOAuth(context.Background(), request, "", account)
		assert.Nil(t, response)
		assert.False(t, handled)
		assert.NoError(t, routeErr)
	}
}

func TestPluginManagerRoutingKeepsOAuthOnLegacyPathWithoutEnabledBinding(t *testing.T) {
	manager := &svc_integrations.PluginManager{}
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://example.com/v1/responses", nil)
	require.NoError(t, err)
	account := &svc_contracts.Account{ID: 10, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}

	response, handled, routeErr := manager.RoundTripOpenAIOAuth(context.Background(), request, "", account)

	assert.Nil(t, response)
	assert.False(t, handled)
	assert.NoError(t, routeErr)
}

func TestPluginManagerRoutingSelectsOnlyEligibleOpenAIOAuthAccounts(t *testing.T) {
	manager := &svc_integrations.PluginManager{}
	manager.Route.Store(&svc_integrations.PluginRoute{InternalPluginID: 1, RolloutPercent: 100, Unavailable: "测试不可用"})

	assert.True(t, manager.ShouldRouteOpenAIOAuth(&svc_contracts.Account{ID: 10, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth}))
	assert.False(t, manager.ShouldRouteOpenAIOAuth(&svc_contracts.Account{ID: 10, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey}))
	assert.False(t, manager.ShouldRouteOpenAIOAuth(&svc_contracts.Account{ID: 10, Platform: svc_contracts.PlatformGrok, Type: svc_contracts.AccountTypeOAuth}))
	assert.False(t, manager.ShouldRouteOpenAIOAuth(nil))
}

func TestOpenAIGatewayPluginRoutingPreservesAPIKeyAndFailsClosedForOAuth(t *testing.T) {
	manager := &svc_integrations.PluginManager{}
	manager.Route.Store(&svc_integrations.PluginRoute{InternalPluginID: 1, RolloutPercent: 100, Unavailable: "测试不可用"})
	upstream := &pluginRoutingHTTPUpstream{}
	service := &svc_gateway.OpenAIGatewayService{InternalPluginManager: manager, HttpUpstream: upstream}

	apiKeyRequest, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://example.com/v1/responses", nil)
	require.NoError(t, err)
	apiKeyResponse, err := service.DoOpenAIUpstream(apiKeyRequest, "", &svc_contracts.Account{
		ID: 1, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Concurrency: 1,
	})
	require.NoError(t, err)
	require.NotNil(t, apiKeyResponse)
	_ = apiKeyResponse.Body.Close()
	assert.Equal(t, 1, upstream.doCalls)

	oauthRequest, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://example.com/v1/responses", nil)
	require.NoError(t, err)
	oauthResponse, err := service.DoOpenAIUpstream(oauthRequest, "", &svc_contracts.Account{
		ID: 2, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Concurrency: 1,
	})
	require.Error(t, err)
	assert.Nil(t, oauthResponse)
	assert.Contains(t, err.Error(), "插件不可用")
	assert.Equal(t, 1, upstream.doCalls)
}

func TestStablePluginBucketIsDeterministicAndBounded(t *testing.T) {
	for id := int64(1); id <= 1000; id++ {
		first := svc_integrations.StablePluginBucket(id)
		assert.Equal(t, first, svc_integrations.StablePluginBucket(id))
		assert.Less(t, first, uint64(100))
	}
}

type statusStubRepository struct {
	svc_integrations.PluginRepository
}

func (r *statusStubRepository) GetByID(context.Context, int64) (*svc_integrations.PluginInstallation, error) {
	return &svc_integrations.PluginInstallation{ID: 7}, nil
}

// Status is the read-only, ungated runtime-status channel: when the plugin is not
// running it must report "not running" with no status blob and never error or start
// a runtime (that side-effecting behaviour belongs to Test, not Status).
func TestPluginManagerStatusReportsNotRunningWithoutRuntime(t *testing.T) {
	manager := &svc_integrations.PluginManager{InternalRepo: &statusStubRepository{}}
	resp, err := manager.Status(context.Background(), 7)
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.False(t, resp.Healthy)
	assert.Equal(t, "插件未运行", resp.Message)
	assert.Empty(t, resp.StatusJson)
}
