//go:build unit

package identity_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

type updateFieldsAPIKeyRepoStub struct {
	quotaBaseAPIKeyRepoStub
	key          *svc_contracts.APIKey
	updateFields []svc_contracts.APIKeyUpdateFields
}

// IncrementQuotaUsed 模拟计费热路径上的原子递增：只动 quota_used。
func (s *updateFieldsAPIKeyRepoStub) IncrementQuotaUsed(_ context.Context, _ int64, amount float64) (float64, error) {
	s.key.QuotaUsed += amount
	return s.key.QuotaUsed, nil
}

func (s *updateFieldsAPIKeyRepoStub) GetByID(context.Context, int64) (*svc_contracts.APIKey, error) {
	clone := *s.key
	return &clone, nil
}

func (s *updateFieldsAPIKeyRepoStub) Update(_ context.Context, _ *svc_contracts.APIKey, fields svc_contracts.APIKeyUpdateFields) error {
	s.updateFields = append(s.updateFields, fields)
	return nil
}

func newUpdateFieldsAPIKeyService(key *svc_contracts.APIKey) (*svc_identity.APIKeyService, *updateFieldsAPIKeyRepoStub) {
	repo := &updateFieldsAPIKeyRepoStub{key: key}
	return &svc_identity.APIKeyService{ApiKeyRepo: repo}, repo
}

func TestAPIKeyUpdate_OnlyDeclaresRequestedColumns(t *testing.T) {
	name := "renamed"
	quota := 500.0
	rateLimit := 42.0
	whitelist := []string{"10.0.0.1"}

	tests := []struct {
		name string
		req  svc_identity.UpdateAPIKeyRequest
		want svc_contracts.APIKeyUpdateFields
	}{
		{
			name: "name only",
			req:  svc_identity.UpdateAPIKeyRequest{Name: &name},
			want: svc_contracts.APIKeyUpdateFields{Name: true},
		},
		{
			name: "quota only",
			req:  svc_identity.UpdateAPIKeyRequest{Quota: &quota},
			want: svc_contracts.APIKeyUpdateFields{Quota: true},
		},
		{
			name: "rate limit threshold only",
			req:  svc_identity.UpdateAPIKeyRequest{RateLimit5h: &rateLimit},
			want: svc_contracts.APIKeyUpdateFields{RateLimits: true},
		},
		{
			name: "ip whitelist only",
			req:  svc_identity.UpdateAPIKeyRequest{IPWhitelist: &whitelist},
			want: svc_contracts.APIKeyUpdateFields{IPRules: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo := newUpdateFieldsAPIKeyService(&svc_contracts.APIKey{
				ID:        1,
				UserID:    7,
				Key:       "sk-test",
				Name:      "before",
				Status:    svc_contracts.StatusActive,
				Quota:     100,
				QuotaUsed: 30,
				Usage5h:   12,
			})

			_, err := svc.Update(context.Background(), 1, 7, tt.req)
			require.NoError(t, err)
			require.Equal(t, []svc_contracts.APIKeyUpdateFields{tt.want}, repo.updateFields)
		})
	}
}

// 显式重置仍需声明对应的列，避免收窄写入列时把功能改坏。
func TestAPIKeyUpdate_DeclaresUsageColumnsOnExplicitReset(t *testing.T) {
	reset := true
	svc, repo := newUpdateFieldsAPIKeyService(&svc_contracts.APIKey{
		ID: 1, UserID: 7, Key: "sk-test", Status: svc_contracts.StatusActive, Quota: 100, QuotaUsed: 30, Usage5h: 12,
	})

	_, err := svc.Update(context.Background(), 1, 7, svc_identity.UpdateAPIKeyRequest{
		ResetQuota:          &reset,
		ResetRateLimitUsage: &reset,
	})
	require.NoError(t, err)
	require.Equal(t, []svc_contracts.APIKeyUpdateFields{{QuotaUsed: true, RateLimitUsage: true}}, repo.updateFields)
}

// 配额扩容会顺带把 quota_exhausted 复活为 active，此时必须声明 status。
func TestAPIKeyUpdate_DeclaresStatusWhenReactivated(t *testing.T) {
	quota := 500.0
	svc, repo := newUpdateFieldsAPIKeyService(&svc_contracts.APIKey{
		ID: 1, UserID: 7, Key: "sk-test", Status: svc_identity.StatusAPIKeyQuotaExhausted, Quota: 100, QuotaUsed: 100,
	})

	_, err := svc.Update(context.Background(), 1, 7, svc_identity.UpdateAPIKeyRequest{Quota: &quota})
	require.NoError(t, err)
	require.Equal(t, []svc_contracts.APIKeyUpdateFields{{Quota: true, Status: true}}, repo.updateFields)
}

// 计费热路径把 Key 标记为配额耗尽时只写 status，
// 否则会把刚原子递增的 quota_used 按快照覆盖掉。
func TestUpdateQuotaUsed_ExhaustedMarkOnlyDeclaresStatus(t *testing.T) {
	repo := &updateFieldsAPIKeyRepoStub{key: &svc_contracts.APIKey{
		ID: 1, UserID: 7, Key: "sk-test", Status: svc_contracts.StatusActive, Quota: 10, QuotaUsed: 10,
	}}
	svc := &svc_identity.APIKeyService{ApiKeyRepo: repo}

	require.NoError(t, svc.UpdateQuotaUsed(context.Background(), 1, 5))
	require.Equal(t, []svc_contracts.APIKeyUpdateFields{{Status: true}}, repo.updateFields)
}
