package gateway

import (
	config "github.com/Wei-Shaw/sub2api/internal/config"
	responseheaders "github.com/Wei-Shaw/sub2api/internal/util/responseheaders"
)

func CompileResponseHeaderFilter(cfg *config.Config) *responseheaders.CompiledHeaderFilter {
	if cfg == nil {
		return nil
	}
	return responseheaders.CompileHeaderFilter(cfg.Security.ResponseHeaders)
}
