package upstreamauth

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/Wei-Shaw/sub2api/internal/service/account"
	"net/http"
	"sync/atomic"
)

// PATRuntimeHooks keeps trusted runtime policy owned by the application's wiring layer.
// Providers are invoked on every request so live identity updates remain visible.
type PATRuntimeHooks struct {
	ApplyIdentity func(http.Header)
	WhoamiURL     func() string
}

var patRuntimeHooks atomic.Pointer[PATRuntimeHooks]

func ConfigurePATRuntimeHooks(hooks PATRuntimeHooks) { patRuntimeHooks.Store(&hooks) }

func patWhoamiURL() string {
	if hooks := patRuntimeHooks.Load(); hooks != nil && hooks.WhoamiURL != nil {
		return hooks.WhoamiURL()
	}
	return OpenAICodexPATWhoamiURL
}

func ApplyCodexCanonicalAuthIdentity(h http.Header) {
	if hooks := patRuntimeHooks.Load(); hooks != nil && hooks.ApplyIdentity != nil {
		hooks.ApplyIdentity(h)
		return
	}
	if h == nil {
		return
	}
	originator, userAgent, ok := openai.PairCodexClientIdentity(account.CodexCLIUserAgent)
	if !ok {
		originator, userAgent = openai.CodexDefaultOriginator, account.CodexCLIUserAgent
	}
	originator, userAgent, _ = openai.NormalizeCodexClientIdentityToCLI(originator, userAgent)
	h.Set("user-agent", userAgent)
	h.Set("originator", originator)
}
