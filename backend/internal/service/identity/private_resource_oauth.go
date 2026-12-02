package identity

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	uuid "github.com/google/uuid"
	time "time"
)

type PrivateResourceOAuthRepository interface {
	SaveResourceOAuthSession(context.Context, string, int64, string, string, time.Time) error
	ClaimResourceOAuthSession(context.Context, string, int64) (string, string, error)
}

func (s *ResourceService) SaveOAuthSession(ctx context.Context, userID int64, platform, payload string) (string, error) {
	if !s.credentialStorageReady {
		return "", svc_contracts.ErrResourceUnavailable
	}
	repo, ok := s.accounts.(PrivateResourceOAuthRepository)
	if !ok {
		return "", svc_contracts.ErrResourceUnavailable
	}
	encoded, err := s.encryptor.Encrypt(payload)
	if err != nil {
		return "", svc_contracts.ErrResourceUnavailable
	}
	id := uuid.NewString()
	if err := repo.SaveResourceOAuthSession(ctx, id, userID, platform, encoded, time.Now().Add(15*time.Minute)); err != nil {
		return "", err
	}
	return id, nil
}

func (s *ResourceService) ClaimOAuthSession(ctx context.Context, userID int64, id string) (string, string, error) {
	repo, ok := s.accounts.(PrivateResourceOAuthRepository)
	if !ok {
		return "", "", svc_contracts.ErrResourceUnavailable
	}
	platform, encoded, err := repo.ClaimResourceOAuthSession(ctx, id, userID)
	if err != nil {
		return "", "", err
	}
	payload, err := s.encryptor.Decrypt(encoded)
	if err != nil {
		return "", "", svc_contracts.ErrResourceUnavailable
	}
	return platform, payload, nil
}

func (s *ResourceService) CreateOAuth(ctx context.Context, userID int64, name, platform, testModel string, credentials map[string]any, allowedModels *[]string, groupID *int64) (*svc_contracts.Account, error) {
	return s.CreateWithInput(ctx, userID, ResourceCreateInput{Name: name, Platform: platform, Type: svc_contracts.AccountTypeOAuth, TestModel: testModel, AllowedModels: allowedModels, GroupID: groupID, Credentials: credentials, trustedCredentials: true})
}
