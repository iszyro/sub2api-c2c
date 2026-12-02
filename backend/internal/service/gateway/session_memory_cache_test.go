package gateway_test

import (
	context "context"
	fmt "fmt"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	strings "strings"
	testing "testing"
	time "time"
)

func TestOpenAICompatSessionCachesExpireWithoutRevisit(t *testing.T) {
	cfg := &config.Config{}
	cfg.Gateway.OpenAIWS.StickyResponseIDTTLSeconds = 1
	s := &svc_gateway.OpenAIGatewayService{Cfg: cfg}
	require.True(t, s.OpenaiCompatAnthropicDigestSessions.SetSweepInterval(5*time.Millisecond))
	require.True(t, s.OpenaiCompatSessionResponses.SetSweepInterval(5*time.Millisecond))
	t.Cleanup(s.CloseOpenAIWSPool)
	account := &svc_contracts.Account{ID: 1}
	for i := 0; i < 100; i++ {
		key := fmt.Sprintf("session-%d", i)
		s.BindOpenAICompatAnthropicDigestPromptCacheKey(account, 1, "u:"+key, key, "")
		s.BindOpenAICompatSessionResponseID(context.Background(), nil, account, key, "resp-test")
	}
	require.Equal(t, 100, s.OpenaiCompatAnthropicDigestSessions.ItemCount())
	require.Equal(t, 100, s.OpenaiCompatSessionResponses.ItemCount())
	require.Eventually(t, func() bool {
		return s.OpenaiCompatAnthropicDigestSessions.ItemCount() == 0 && s.OpenaiCompatSessionResponses.ItemCount() == 0
	}, 2*time.Second, 10*time.Millisecond)
}

func BenchmarkDigestSessionLookupMiss(b *testing.B) {
	for _, n := range []int{100, 1000, 5000} {
		chain := strings.TrimSuffix(strings.Repeat("u:0123456789abc-", n), "-")
		b.Run(fmt.Sprintf("OpenAICompat/messages_%d", n), func(b *testing.B) {
			s := &svc_gateway.OpenAIGatewayService{}
			b.Cleanup(s.CloseOpenAIWSPool)
			account := &svc_contracts.Account{ID: 1}
			s.BindOpenAICompatAnthropicDigestPromptCacheKey(account, 1, "u:unrelated", "cache-key", "")
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				s.FindOpenAICompatAnthropicDigestPromptCacheKey(account, 1, chain)
			}
		})
		b.Run(fmt.Sprintf("SharedStore/messages_%d", n), func(b *testing.B) {
			s := svc_gateway.NewDigestSessionStore()
			b.Cleanup(s.Close)
			s.Save(1, "prefix", "u:unrelated", "uuid", 1, "")
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				s.Find(1, "prefix", chain)
			}
		})
	}
}
