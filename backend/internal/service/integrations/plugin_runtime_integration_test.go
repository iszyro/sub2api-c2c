package integrations_test

import (
	bytes "bytes"
	context "context"
	errors "errors"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_integrations "github.com/Wei-Shaw/sub2api/internal/service/integrations"
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
	io "io"
	http "net/http"
	httptest "net/http/httptest"
	os "os"
	filepath "path/filepath"
	testing "testing"
	time "time"
)

type pluginFailingRequestBody struct{}

func (pluginFailingRequestBody) Read([]byte) (int, error) {
	return 0, errors.New("测试请求体读取失败")
}

func (pluginFailingRequestBody) Close() error { return nil }

func TestPluginRuntimeIntegration(t *testing.T) {
	packagePath := os.Getenv("SUB2API_TEST_PLUGIN_PACKAGE")
	if packagePath == "" {
		t.Skip("未提供 SUB2API_TEST_PLUGIN_PACKAGE，跳过本地插件进程集成测试")
	}
	packageFile, err := os.Open(packagePath)
	require.NoError(t, err)
	defer func() { _ = packageFile.Close() }()

	root := t.TempDir()
	cfg := testPluginConfig(root, false)
	installer := svc_integrations.NewPluginPackageInstaller(cfg, svc_integrations.PluginHostInfo{Version: "0.1.179", BuildType: "release"})
	installation, err := installer.Install(context.Background(), packageFile, nil)
	require.NoError(t, err)
	assert.Equal(t, svc_integrations.PluginSignatureTrusted, installation.SignatureStatus)
	for _, relative := range []string{
		"ui/index.html",
		"ui/assets/styles.css",
		"ui/assets/bridge-v1.js",
		"ui/assets/app.js",
	} {
		assert.FileExists(t, filepath.Join(installation.InstallPath, filepath.FromSlash(relative)))
	}

	runtime, err := svc_integrations.StartPluginRuntime(context.Background(), installation, 10*time.Second, filepath.Join(root, "runtime"), nil)
	require.NoError(t, err)
	defer runtime.Kill()
	require.NoError(t, runtime.ValidateAndApplyConfig(context.Background(), []byte(`{
		"request_timeout_seconds":30,
		"response_header_timeout_seconds":10,
		"idle_connection_timeout_seconds":30,
		"max_idle_connections":10,
		"max_idle_connections_per_host":5,
		"enable_http2":true,
		"tls_min_version":"1.2",
		"proxy_mode":"disabled",
		"extra_headers":{"X-Plugin-Test":"enabled"}
	}`)))

	upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		body, readErr := io.ReadAll(request.Body)
		require.NoError(t, readErr)
		assert.Equal(t, "payload", string(body))
		assert.Equal(t, "enabled", request.Header.Get("X-Plugin-Test"))
		assert.Equal(t, int64(len("payload")), request.ContentLength)
		assert.Empty(t, request.TransferEncoding)
		writer.Header().Set("X-Upstream", "plugin-runtime")
		writer.WriteHeader(http.StatusCreated)
		_, _ = writer.Write([]byte("response-through-plugin"))
	}))
	defer upstream.Close()

	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, upstream.URL, bytes.NewBufferString("payload"))
	require.NoError(t, err)
	request.Header.Set("Content-Type", "application/json")
	account := &svc_contracts.Account{ID: 42, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeOAuth, Concurrency: 1}
	require.True(t, runtime.BeginRequest())
	response, err := runtime.InternalRoundTrip(context.Background(), request, "", account)
	if err != nil {
		runtime.FinishRequest()
	}
	require.NoError(t, err)
	body, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, response.StatusCode)
	assert.Equal(t, "plugin-runtime", response.Header.Get("X-Upstream"))
	assert.Equal(t, "response-through-plugin", string(body))
	assert.Equal(t, int64(len("response-through-plugin")), response.ContentLength)
	require.NoError(t, response.Body.Close())

	failingRequest, err := http.NewRequestWithContext(context.Background(), http.MethodPost, upstream.URL, pluginFailingRequestBody{})
	require.NoError(t, err)
	failingRequest.ContentLength = -1
	require.True(t, runtime.BeginRequest())
	started := time.Now()
	_, err = runtime.InternalRoundTrip(context.Background(), failingRequest, "", account)
	runtime.FinishRequest()
	require.Error(t, err)
	assert.Less(t, time.Since(started), 2*time.Second)
}
