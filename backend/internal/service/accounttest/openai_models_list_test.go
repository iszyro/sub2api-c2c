package accounttest_test

import (
	io "io"
	http "net/http"
	strings "strings"
)

func ordinaryModelsUpstreamResponse(body string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}
