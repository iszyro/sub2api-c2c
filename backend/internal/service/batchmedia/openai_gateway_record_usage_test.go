package batchmedia_test

import (
	context "context"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

type openAIRecordUsageLogRepoStub struct {
	svc_contracts.UsageLogRepository

	inserted   bool
	err        error
	calls      int
	lastLog    *svc_contracts.UsageLog
	lastCtxErr error
}

func (s *openAIRecordUsageLogRepoStub) Create(ctx context.Context, log *svc_contracts.UsageLog) (bool, error) {
	s.calls++
	s.lastLog = log
	s.lastCtxErr = ctx.Err()
	return s.inserted, s.err
}
