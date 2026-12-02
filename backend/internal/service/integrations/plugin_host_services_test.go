package integrations_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_integrations "github.com/Wei-Shaw/sub2api/internal/service/integrations"
	pluginv1 "github.com/Wei-Shaw/sub2api/pkg/pluginapi/v1"
	require "github.com/stretchr/testify/require"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
	sort "sort"
	strings "strings"
	sync "sync"
	testing "testing"
	time "time"
)

// fakePluginKVStore 是内存版 PluginKVStore，按 (pluginKey, namespace, key) 三元组隔离，
// 用于确定性地验证宿主服务端的校验与命名空间隔离逻辑。
type fakePluginKVStore struct {
	mu     sync.Mutex
	values map[string][]byte
	ttls   map[string]time.Duration
}

func newFakePluginKVStore() *fakePluginKVStore {
	return &fakePluginKVStore{values: map[string][]byte{}, ttls: map[string]time.Duration{}}
}

func (f *fakePluginKVStore) compose(pluginKey, namespace, key string) string {
	return pluginKey + "\x00" + namespace + "\x00" + key
}

func (f *fakePluginKVStore) Get(_ context.Context, pluginKey, namespace, key string) ([]byte, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	value, ok := f.values[f.compose(pluginKey, namespace, key)]
	if !ok {
		return nil, false, nil
	}
	return append([]byte(nil), value...), true, nil
}

func (f *fakePluginKVStore) Set(_ context.Context, pluginKey, namespace, key string, value []byte, ttl time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	composed := f.compose(pluginKey, namespace, key)
	f.values[composed] = append([]byte(nil), value...)
	f.ttls[composed] = ttl
	return nil
}

func (f *fakePluginKVStore) Delete(_ context.Context, pluginKey, namespace, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	composed := f.compose(pluginKey, namespace, key)
	delete(f.values, composed)
	delete(f.ttls, composed)
	return nil
}

func (f *fakePluginKVStore) List(_ context.Context, pluginKey, namespace, keyPrefix string, limit int) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	prefix := f.compose(pluginKey, namespace, keyPrefix)
	scope := f.compose(pluginKey, namespace, "")
	var keys []string
	for composed := range f.values {
		if strings.HasPrefix(composed, prefix) {
			keys = append(keys, strings.TrimPrefix(composed, scope))
		}
	}
	sort.Strings(keys)
	if limit > 0 && len(keys) > limit {
		keys = keys[:limit]
	}
	return keys, nil
}

type fakeAccountDirectory struct {
	infos     []svc_gateway.PluginAccountInfo
	identity  *svc_gateway.PluginOutboundIdentity
	lastReq   int64
	lastScope svc_contracts.PluginAccountScope
}

func (f *fakeAccountDirectory) ListPluginAccounts(_ context.Context, scope svc_contracts.PluginAccountScope, _, _ string) ([]svc_gateway.PluginAccountInfo, error) {
	f.lastScope = scope
	return f.infos, nil
}

func (f *fakeAccountDirectory) ResolvePluginOutboundIdentity(_ context.Context, scope svc_contracts.PluginAccountScope, accountID int64) (*svc_gateway.PluginOutboundIdentity, error) {
	f.lastScope = scope
	f.lastReq = accountID
	if f.identity == nil || f.identity.AccountID != accountID {
		return nil, nil
	}
	return f.identity, nil
}

func TestPluginAccountScopeFromManifest(t *testing.T) {

	match := svc_integrations.PluginManifest{Capabilities: []svc_integrations.PluginCapability{{ID: svc_integrations.PluginCapabilityOpenAIOAuthOutbound, Platform: svc_contracts.PlatformOpenAI, AccountType: svc_contracts.AccountTypeOAuth}}}
	scope := svc_integrations.PluginAccountScopeFromManifest(match)
	if scope.Empty() {
		t.Fatal("declared OpenAI OAuth capability must grant a non-empty scope")
	}
	if !scope.Contains(svc_contracts.PlatformOpenAI, svc_contracts.AccountTypeOAuth) {
		t.Fatal("scope must contain (openai, oauth)")
	}
	if scope.Contains("anthropic", "oauth") {
		t.Fatal("scope must not leak to other platforms")
	}

	spoof := svc_integrations.PluginManifest{Capabilities: []svc_integrations.PluginCapability{{ID: svc_integrations.PluginCapabilityOpenAIOAuthOutbound, Platform: "anthropic", AccountType: "apikey"}}}
	spoofScope := svc_integrations.PluginAccountScopeFromManifest(spoof)
	if spoofScope.Contains("anthropic", "apikey") {
		t.Fatal("granted scope must be pinned to the capability id, not the declared platform/type")
	}
	if !spoofScope.Contains(svc_contracts.PlatformOpenAI, svc_contracts.AccountTypeOAuth) {
		t.Fatal("known capability must still grant its pinned (openai, oauth) scope")
	}

	unknown := svc_integrations.PluginManifest{Capabilities: []svc_integrations.PluginCapability{{ID: "some.other.capability", Platform: "x", AccountType: "y"}}}
	if !svc_integrations.PluginAccountScopeFromManifest(unknown).Empty() {
		t.Fatal("unknown capability must grant an empty scope")
	}
	if !svc_integrations.PluginAccountScopeFromManifest(svc_integrations.PluginManifest{}).Empty() {
		t.Fatal("no capability must grant an empty scope")
	}
}

// buildHostServices 只对声明了 OpenAI OAuth 能力的插件注入账号目录。
func TestBuildHostServicesGatesDirectoryByCapability(t *testing.T) {
	dir := &fakeAccountDirectory{}
	m := &svc_integrations.PluginManager{KvStore: newFakePluginKVStore(), AccountDirectory: dir}

	authorized := &svc_integrations.PluginInstallation{PluginKey: "p.authorized", Manifest: svc_integrations.PluginManifest{
		Capabilities: []svc_integrations.PluginCapability{{ID: svc_integrations.PluginCapabilityOpenAIOAuthOutbound, Platform: svc_contracts.PlatformOpenAI, AccountType: svc_contracts.AccountTypeOAuth}},
	}}
	srv := m.BuildHostServices(authorized)
	_, err := srv.ListAccounts(context.Background(), &pluginv1.ListAccountsRequest{})
	require.NoError(t, err)
	require.True(t, dir.lastScope.Contains(svc_contracts.PlatformOpenAI, svc_contracts.AccountTypeOAuth))

	unauthorized := &svc_integrations.PluginInstallation{PluginKey: "p.other", Manifest: svc_integrations.PluginManifest{
		Capabilities: []svc_integrations.PluginCapability{{ID: "some.other.capability", Platform: "x", AccountType: "y"}},
	}}
	srv2 := m.BuildHostServices(unauthorized)
	_, err = srv2.ListAccounts(context.Background(), &pluginv1.ListAccountsRequest{})
	require.Equal(t, codes.Unavailable, status.Code(err), "unauthorized plugin must not receive the account directory")
	_, err = srv2.KVSet(context.Background(), &pluginv1.KVSetRequest{Namespace: "state", Key: "probe", Value: []byte("available")})
	require.NoError(t, err, "KV remains available without directory capability")
	value, err := srv2.KVGet(context.Background(), &pluginv1.KVGetRequest{Namespace: "state", Key: "probe"})
	require.NoError(t, err)
	require.True(t, value.Found)
	require.Equal(t, []byte("available"), value.Value)
}
