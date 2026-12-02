package gateway_test

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	sort "sort"
	testing "testing"
)

func buildOpenAISchedulerBenchmarkCandidates(size int) []svc_gateway.OpenAIAccountCandidateScore {
	if size <= 0 {
		return nil
	}
	candidates := make([]svc_gateway.OpenAIAccountCandidateScore, 0, size)
	for i := 0; i < size; i++ {
		accountID := int64(10_000 + i)
		candidates = append(candidates, svc_gateway.OpenAIAccountCandidateScore{
			InternalAccount: &svc_contracts.Account{
				ID:       accountID,
				Priority: i % 7,
			},
			LoadInfo: &svc_contracts.AccountLoadInfo{
				AccountID:    accountID,
				LoadRate:     (i * 17) % 100,
				WaitingCount: (i * 11) % 13,
			},
			InternalScore:     float64((i*29)%1000) / 100,
			InternalErrorRate: float64((i * 5) % 100 / 100),
			Ttft:              float64(30 + (i*3)%500),
			HasTTFT:           i%3 != 0,
		})
	}
	return candidates
}

func selectTopKOpenAICandidatesBySortBenchmark(candidates []svc_gateway.OpenAIAccountCandidateScore, topK int) []svc_gateway.OpenAIAccountCandidateScore {
	if len(candidates) == 0 {
		return nil
	}
	if topK <= 0 {
		topK = 1
	}
	ranked := append([]svc_gateway.OpenAIAccountCandidateScore(nil), candidates...)
	sort.Slice(ranked, func(i, j int) bool {
		return svc_gateway.IsOpenAIAccountCandidateBetter(ranked[i], ranked[j])
	})
	if topK > len(ranked) {
		topK = len(ranked)
	}
	return ranked[:topK]
}

func BenchmarkOpenAIAccountSchedulerSelectTopK(b *testing.B) {
	cases := []struct {
		name string
		size int
		topK int
	}{
		{name: "n_16_k_3", size: 16, topK: 3},
		{name: "n_64_k_3", size: 64, topK: 3},
		{name: "n_256_k_5", size: 256, topK: 5},
	}

	for _, tc := range cases {
		candidates := buildOpenAISchedulerBenchmarkCandidates(tc.size)
		b.Run(tc.name+"/heap_topk", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				result := svc_gateway.SelectTopKOpenAICandidates(candidates, tc.topK)
				if len(result) == 0 {
					b.Fatal("unexpected empty result")
				}
			}
		})
		b.Run(tc.name+"/full_sort", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				result := selectTopKOpenAICandidatesBySortBenchmark(candidates, tc.topK)
				if len(result) == 0 {
					b.Fatal("unexpected empty result")
				}
			}
		})
	}
}
