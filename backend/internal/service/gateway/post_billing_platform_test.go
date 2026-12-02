//go:build unit

package gateway_test

import (
	context "context"
	ctxkey "github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	testing "testing"
)

func TestPlatformFromAPIKey_NilSafe(t *testing.T) {
	if got := svc_gateway.PlatformFromAPIKey(nil); got != "" {
		t.Errorf("nil APIKey should yield empty string, got %q", got)
	}
}

func TestPlatformFromAPIKey_NilGroup(t *testing.T) {
	k := &svc_contracts.APIKey{Group: nil}
	if got := svc_gateway.PlatformFromAPIKey(k); got != "" {
		t.Errorf("APIKey with nil Group should yield empty string, got %q", got)
	}
}

func TestPlatformFromAPIKey_DerivesFromGroup(t *testing.T) {
	tests := []struct {
		name     string
		platform string
	}{
		{"anthropic", "anthropic"},
		{"openai", "openai"},
		{"gemini", "gemini"},
		{"antigravity", "antigravity"},
		{"empty", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			k := &svc_contracts.APIKey{
				Group: &svc_contracts.Group{Platform: tt.platform},
			}
			got := svc_gateway.PlatformFromAPIKey(k)
			if got != tt.platform {
				t.Errorf("PlatformFromAPIKey(%q) = %q, want %q", tt.platform, got, tt.platform)
			}
		})
	}
}

// TestQuotaPlatform 锁定配额计量口径：ForcePlatform 路由（如 /antigravity）按 ForcePlatform 计，
// 否则回退到 Group 平台。preflight 与 post-billing 共用此口径，保证一致。
func TestQuotaPlatform(t *testing.T) {
	apiKey := &svc_contracts.APIKey{Group: &svc_contracts.Group{Platform: svc_contracts.PlatformAnthropic}}

	t.Run("no force platform falls back to group platform", func(t *testing.T) {
		if got := svc_gateway.QuotaPlatform(context.Background(), apiKey); got != svc_contracts.PlatformAnthropic {
			t.Errorf("QuotaPlatform without force = %q, want %q", got, svc_contracts.PlatformAnthropic)
		}
	})

	t.Run("force platform overrides group platform", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), ctxkey.ForcePlatform, svc_contracts.PlatformAntigravity)
		if got := svc_gateway.QuotaPlatform(ctx, apiKey); got != svc_contracts.PlatformAntigravity {
			t.Errorf("QuotaPlatform with force = %q, want %q", got, svc_contracts.PlatformAntigravity)
		}
	})

	t.Run("empty force platform falls back to group platform", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), ctxkey.ForcePlatform, "")
		if got := svc_gateway.QuotaPlatform(ctx, apiKey); got != svc_contracts.PlatformAnthropic {
			t.Errorf("QuotaPlatform with empty force = %q, want %q", got, svc_contracts.PlatformAnthropic)
		}
	})

	t.Run("nil api key with force platform returns force platform", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), ctxkey.ForcePlatform, svc_contracts.PlatformAntigravity)
		if got := svc_gateway.QuotaPlatform(ctx, nil); got != svc_contracts.PlatformAntigravity {
			t.Errorf("QuotaPlatform(nil) with force = %q, want %q", got, svc_contracts.PlatformAntigravity)
		}
	})
}
