package gateway_test

import (
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	testing "testing"
)

var passthroughImageIntentBenchmarkSink bool

func BenchmarkOpenAIPassthroughImageIntentReuse_LargeBody(b *testing.B) {
	body := buildLargeOpenAIResponsesImageToolBody(32 << 20)

	b.Run("Once", func(b *testing.B) {
		b.SetBytes(int64(len(body)))
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			passthroughImageIntentBenchmarkSink = svc_gateway.IsImageGenerationIntent(svc_gateway.OpenAIResponsesEndpoint, "gpt-5.4", body)
		}
	})

	b.Run("Twice", func(b *testing.B) {
		b.SetBytes(int64(len(body)))
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			permissionIntent := svc_gateway.IsImageGenerationIntent(svc_gateway.OpenAIResponsesEndpoint, "gpt-5.4", body)
			billingIntent := svc_gateway.IsImageGenerationIntent(svc_gateway.OpenAIResponsesEndpoint, "gpt-5.4", body)
			passthroughImageIntentBenchmarkSink = permissionIntent && billingIntent
		}
	})
}
