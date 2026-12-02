package contracts

import (
	atomic "sync/atomic"

	websearch "github.com/Wei-Shaw/sub2api/internal/pkg/websearch"
)

// webSearchManagerPtr stores *websearch.Manager atomically for concurrent safety.
var WebSearchManagerPtr atomic.Pointer[websearch.Manager]

func GetWebSearchManager() *websearch.Manager {
	return WebSearchManagerPtr.Load()
}
