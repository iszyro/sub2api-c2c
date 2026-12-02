package identity_test

import (
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	testing "testing"
)

func TestAPIKeyService_RejectsV10AuthSnapshotWithoutModelAllowlist(t *testing.T) {
	groupID := int64(9)
	svc := &svc_identity.APIKeyService{}

	apiKey, ok, err := svc.ApplyAuthCacheEntry("k-legacy-models-list", &svc_identity.APIKeyAuthCacheEntry{
		Snapshot: &svc_identity.APIKeyAuthSnapshot{
			Version:  10,
			APIKeyID: 1,
			UserID:   2,
			GroupID:  &groupID,
			Status:   svc_contracts.StatusActive,
			User: svc_identity.APIKeyAuthUserSnapshot{
				ID:          2,
				Status:      svc_contracts.StatusActive,
				Role:        svc_contracts.RoleUser,
				Balance:     10,
				Concurrency: 3,
			},
			Group: &svc_identity.APIKeyAuthGroupSnapshot{
				ID:               groupID,
				Name:             "openai",
				Platform:         svc_contracts.PlatformOpenAI,
				Status:           svc_contracts.StatusActive,
				SubscriptionType: svc_administration.SubscriptionTypeStandard,
				RateMultiplier:   1,
			},
		},
	})

	if err != nil {
		t.Fatalf("expected stale snapshot to be ignored without error, got %v", err)
	}
	if ok {
		t.Fatalf("expected v10 auth snapshot to be rejected after model_allowlist was added")
	}
	if apiKey != nil {
		t.Fatalf("expected no API key from stale snapshot, got %#v", apiKey)
	}
}

func TestAPIKeyService_RejectsV15AuthSnapshotWithoutReasoningEffortPolicy(t *testing.T) {
	svc := &svc_identity.APIKeyService{}

	apiKey, ok, err := svc.ApplyAuthCacheEntry("k-legacy-reasoning-mappings", &svc_identity.APIKeyAuthCacheEntry{
		Snapshot: &svc_identity.APIKeyAuthSnapshot{Version: 15},
	})

	if err != nil {
		t.Fatalf("expected stale snapshot to be ignored without error, got %v", err)
	}
	if ok {
		t.Fatal("expected v15 auth snapshot to be rejected after reasoning effort policy was added")
	}
	if apiKey != nil {
		t.Fatalf("expected no API key from stale snapshot, got %#v", apiKey)
	}
}
