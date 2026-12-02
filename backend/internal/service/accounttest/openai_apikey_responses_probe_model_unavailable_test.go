package accounttest_test

import (
	context "context"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_accounttest "github.com/Wei-Shaw/sub2api/internal/service/accounttest"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	require "github.com/stretchr/testify/require"
	io "io"
	http "net/http"
	strings "strings"
	testing "testing"
)

// A 400/404 that only says the probe model does not exist says nothing about
// the /v1/responses endpoint: the verdict must stay inconclusive and the
// account capability must not be overwritten with "unsupported".
func TestResponsesProbeModelUnavailableIsInconclusive(t *testing.T) {
	for _, body := range []string{
		`{"error":{"type":"model_not_found","message":"Model codex-auto-review is not supported by any configured account in this group"}}`,
		`{"error":{"code":"model_not_available"}}`,
		`{"error":{"message":"The model missing does not exist"}}`,
	} {
		require.False(t, svc_accounttest.ResponsesProbeVerdictIsConclusive(404, []byte(body)))
		require.True(t, svc_accounttest.DecideResponsesProbeSupport(404, []byte(body)))
		updates := make(chan map[string]any, 1)
		account := svc_contracts.Account{ID: 96, Platform: svc_contracts.PlatformOpenAI, Type: svc_contracts.AccountTypeAPIKey, Credentials: map[string]any{"api_key": "test", "base_url": "https://upstream.example"}}
		repo := &snapshotUpdateAccountRepo{stubOpenAIAccountRepo: stubOpenAIAccountRepo{accounts: []svc_contracts.Account{account}}, updateExtraCalls: updates}
		svc := &svc_accounttest.AccountTestService{InternalAccountRepo: repo, Cfg: &config.Config{}, HttpUpstream: &httpUpstreamRecorder{resp: &http.Response{
			StatusCode: 404, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)),
		}}}
		svc.ProbeOpenAIAPIKeyResponsesSupport(context.Background(), account.ID)
		select {
		case <-updates:
			t.Fatal("a model failure must not overwrite the account endpoint capability")
		default:
		}
	}
	// A plain 404/405 still means the endpoint does not exist.
	require.True(t, svc_accounttest.ResponsesProbeVerdictIsConclusive(404, []byte("404 page not found")))
	require.False(t, svc_accounttest.DecideResponsesProbeSupport(404, []byte("404 page not found")))
	require.False(t, svc_accounttest.DecideResponsesProbeSupport(405, nil))
}

func TestSelectResponsesProbeModelPrefersGeneralTextModel(t *testing.T) {
	account := &svc_contracts.Account{Credentials: map[string]any{"model_mapping": map[string]any{
		"codex-auto-review": "codex-auto-review", "gpt-image-2": "gpt-image-2", "gpt-5.5": "gpt-5.5",
	}}}
	require.Equal(t, "gpt-5.5", svc_accounttest.SelectResponsesProbeModel(account))
}
