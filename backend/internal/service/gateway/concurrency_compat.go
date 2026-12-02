package gateway

import (
	concurrency "github.com/Wei-Shaw/sub2api/internal/service/concurrency"
)

var ErrOpenAIWSIngressLeaseLost = concurrency.ErrOpenAIWSIngressLeaseLost

func generateRequestID() string { return concurrency.GenerateRequestID() }
