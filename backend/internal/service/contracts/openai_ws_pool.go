package contracts

import (
	errors "errors"

	http "net/http"
)

var (
	ErrOpenAIWSConnClosed               = errors.New("openai ws connection closed")
	ErrOpenAIWSConnQueueFull            = errors.New("openai ws connection queue full")
	ErrOpenAIWSPreferredConnUnavailable = errors.New("openai ws preferred connection unavailable")
	ErrOpenAIWSPoolChanged              = errors.New("openai ws account pool changed")
)

func CloneHeader(src http.Header) http.Header {
	if src == nil {
		return nil
	}
	dst := make(http.Header, len(src))
	for k, vals := range src {
		if len(vals) == 0 {
			dst[k] = nil
			continue
		}
		copied := make([]string, len(vals))
		copy(copied, vals)
		dst[k] = copied
	}
	return dst
}
