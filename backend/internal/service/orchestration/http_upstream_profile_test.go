package orchestration_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	testing "testing"
)

func TestWithHTTPUpstreamProfile_DefaultKeepsContext(t *testing.T) {
	ctx := context.Background()
	got := svc_contracts.WithHTTPUpstreamProfile(ctx, svc_contracts.HTTPUpstreamProfileDefault)
	if got != ctx {
		t.Fatal("default profile should not wrap context")
	}
}

func TestWithHTTPUpstreamProfile_OpenAI(t *testing.T) {
	ctx := svc_contracts.WithHTTPUpstreamProfile(context.TODO(), svc_contracts.HTTPUpstreamProfileOpenAI)
	if profile := svc_orchestration.HTTPUpstreamProfileFromContext(ctx); profile != svc_contracts.HTTPUpstreamProfileOpenAI {
		t.Fatalf("expected profile %q, got %q", svc_contracts.HTTPUpstreamProfileOpenAI, profile)
	}
}

func TestWithHTTPUpstreamProfile_LongStream(t *testing.T) {
	ctx := svc_contracts.WithHTTPUpstreamProfile(context.TODO(), svc_contracts.HTTPUpstreamProfileLongStream)
	if profile := svc_orchestration.HTTPUpstreamProfileFromContext(ctx); profile != svc_contracts.HTTPUpstreamProfileLongStream {
		t.Fatalf("expected profile %q, got %q", svc_contracts.HTTPUpstreamProfileLongStream, profile)
	}
}

func TestWithHTTPUpstreamRedirectsDisabled(t *testing.T) {
	//nolint:staticcheck // Exercises the defensive nil-context fallback.
	ctx := svc_contracts.WithHTTPUpstreamRedirectsDisabled(nil)
	if !svc_orchestration.HTTPUpstreamRedirectsDisabled(ctx) {
		t.Fatal("expected redirects to be disabled")
	}
	if svc_orchestration.HTTPUpstreamRedirectsDisabled(context.Background()) {
		t.Fatal("redirects should remain enabled by default")
	}
}

func TestWithHTTPUpstreamPublicHostsOnly(t *testing.T) {
	//nolint:staticcheck // Exercises the defensive nil-context fallback.
	ctx := svc_gateway.WithHTTPUpstreamPublicHostsOnly(nil)
	if !svc_orchestration.HTTPUpstreamPublicHostsOnly(ctx) {
		t.Fatal("expected public-hosts-only marker to be set")
	}
	if svc_orchestration.HTTPUpstreamPublicHostsOnly(context.Background()) {
		t.Fatal("marker must be absent by default")
	}
	if svc_orchestration.HTTPUpstreamRedirectsDisabled(ctx) {
		t.Fatal("public-hosts-only must not disable redirects")
	}
}
