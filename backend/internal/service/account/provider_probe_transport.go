package account

import (
	"fmt"
	"net/http"
)

// ProbeHTTP is the HTTP operation required by account balance and quota probes.
type ProbeHTTP interface {
	Do(req *http.Request, proxyURL string, accountID int64, accountConcurrency int) (*http.Response, error)
}

func truncateProbeError(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + fmt.Sprintf("...(%d more)", len(s)-n)
}
