package identity_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	"github.com/stretchr/testify/require"
)

func TestPrivateResourceModelsPersistAndRestrictBoundKey(t *testing.T) {
	repo := &privateResourceTestRepo{}
	crypt := privateResourceTestEncryptor{}
	svc := newResourceServiceForTest(repo, crypt, &config.Config{Totp: config.TotpConfig{EncryptionKeyConfigured: true}})
	models := []string{" gpt-4o ", "gpt-4o", "custom-model"}
	svc.VerifyAccount = func(_ context.Context, _ *contracts.Account, model string) error {
		require.Equal(t, "gpt-4o", model)
		return nil
	}
	account, err := svc.CreateWithInput(context.Background(), 7, identity.ResourceCreateInput{Name: "restricted", APIKey: "test-key", AllowedModels: &models})
	require.NoError(t, err)
	credentials, err := identity.DecodePrivateResourceCredentials(crypt, account.Credentials)
	require.NoError(t, err)
	require.Equal(t, map[string]any{"gpt-4o": "gpt-4o", "custom-model": "custom-model"}, credentials["model_mapping"])
	// Exercise the []any representation returned after reading JSON from storage.
	encoded, err := json.Marshal(account.Extra)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(encoded, &account.Extra))
	key := &contracts.APIKey{UserID: 7, GroupID: &account.GroupIDs[0], Group: &contracts.Group{ID: account.GroupIDs[0], OwnerUserID: account.OwnerUserID, Platform: account.Platform}}
	keys := &identity.APIKeyService{Resources: svc}
	_, err = keys.PrepareResourceScope(context.Background(), key)
	require.NoError(t, err)
	require.Equal(t, account.GroupIDs[0], *key.GroupID)
	ctx, err := keys.PrepareResourceScope(context.Background(), key)
	require.NoError(t, err)
	members, scoped := identity.PrivateResourceCandidates(ctx, []string{account.Platform})
	require.True(t, scoped)
	require.Len(t, members, 1)
	require.True(t, members[0].AllowsResourceModel("gpt-4o"))
	require.False(t, members[0].AllowsResourceModel("not-selected"))

}

func TestPrivateResourceModelsRejectInvalidLists(t *testing.T) {
	svc := newResourceServiceForTest(&privateResourceTestRepo{}, privateResourceTestEncryptor{}, &config.Config{})
	for _, models := range [][]string{{}, {""}, {"*"}, {"gpt-*"}, {"two models"}, {"model\nname"}, {strings.Repeat("x", 201)}, make([]string, 201)} {
		_, err := svc.BuildResource(7, identity.ResourceCreateInput{Name: "restricted", APIKey: "test-key", AllowedModels: &models})
		require.ErrorIs(t, err, contracts.ErrResourceInvalid)
	}
	models := []string{"chosen"}
	_, err := svc.BuildResource(7, identity.ResourceCreateInput{Name: "restricted", APIKey: "test-key", AllowedModels: &models, TestModel: "not-selected"})
	require.ErrorIs(t, err, contracts.ErrResourceInvalid)
}

func TestPrivateResourceOAuthPreservesSelectedModels(t *testing.T) {
	repo := &privateResourceTestRepo{}
	svc := newResourceServiceForTest(repo, privateResourceTestEncryptor{}, &config.Config{Totp: config.TotpConfig{EncryptionKeyConfigured: true}})
	models := []string{"selected-model"}
	svc.VerifyAccount = func(_ context.Context, _ *contracts.Account, model string) error {
		require.Equal(t, "selected-model", model)
		return nil
	}
	account, err := svc.CreateOAuth(context.Background(), 7, "OAuth", contracts.PlatformOpenAI, "", map[string]any{"access_token": "test-access"}, &models, nil)
	require.NoError(t, err)
	require.Equal(t, models, account.Extra["resource_allowed_models"])
}
