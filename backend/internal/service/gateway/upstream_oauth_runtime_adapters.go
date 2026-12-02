package gateway

import (
	upstreamauth "github.com/Wei-Shaw/sub2api/internal/service/upstreamauth"
)

func init() {
	upstreamauth.ConfigurePATRuntimeHooks(upstreamauth.PATRuntimeHooks{
		ApplyIdentity: ApplyCodexCanonicalAuthIdentity,
		WhoamiURL:     func() string { return OpenAICodexPATWhoamiURL },
	})
}
