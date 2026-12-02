package gateway_test

import (
	context "context"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

type stubIdentityCache struct {
	fingerprint *svc_contracts.Fingerprint
	setCalls    int
	lastSet     *svc_contracts.Fingerprint
}

func (s *stubIdentityCache) GetFingerprint(_ context.Context, _ int64) (*svc_contracts.Fingerprint, error) {
	if s.fingerprint == nil {
		return nil, nil
	}
	clone := *s.fingerprint
	return &clone, nil
}

func (s *stubIdentityCache) SetFingerprint(_ context.Context, _ int64, fp *svc_contracts.Fingerprint) error {
	s.setCalls++
	clone := *fp
	s.lastSet = &clone
	s.fingerprint = &clone
	return nil
}

func (s *stubIdentityCache) GetMaskedSessionID(_ context.Context, _ int64) (string, error) {
	return "", nil
}

func (s *stubIdentityCache) SetMaskedSessionID(_ context.Context, _ int64, _ string) error {
	return nil
}
