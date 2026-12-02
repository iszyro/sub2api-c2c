//go:build unit

package identity_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestUpdateProfile_OnlyDeclaresRequestedColumns(t *testing.T) {
	username := "renamed"
	tests := []struct {
		name string
		req  svc_identity.UpdateProfileRequest
		want svc_contracts.UserUpdateFields
	}{
		{
			name: "username only",
			req:  svc_identity.UpdateProfileRequest{Username: &username},
			want: svc_contracts.UserUpdateFields{Username: true},
		},
		{
			name: "notify settings only",
			req:  svc_identity.UpdateProfileRequest{BalanceNotifyEnabled: svc_orchestration.BoolPtr(true)},
			want: svc_contracts.UserUpdateFields{BalanceNotifySettings: true},
		},
		{
			name: "username and notify threshold",
			req:  svc_identity.UpdateProfileRequest{Username: &username, BalanceNotifyThreshold: svc_orchestration.Float64Ptr(1.5)},
			want: svc_contracts.UserUpdateFields{Username: true, BalanceNotifySettings: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockUserRepo{getByIDUser: &svc_contracts.User{ID: 7, Balance: 0.30, Status: svc_contracts.StatusActive}}
			svc := svc_identity.NewUserService(repo, nil, nil, nil)

			_, err := svc.UpdateProfile(context.Background(), 7, tt.req)
			require.NoError(t, err)
			require.Equal(t, []svc_contracts.UserUpdateFields{tt.want}, repo.updateFields)
		})
	}
}

// 只改头像时用户行没有任何列要写，不应产生一次整行更新。
func TestUpdateProfile_AvatarOnlySkipsUserRowWrite(t *testing.T) {
	repo := &mockUserRepo{getByIDUser: &svc_contracts.User{ID: 7, Balance: 0.30}}
	svc := svc_identity.NewUserService(repo, nil, nil, nil)

	avatar := "https://cdn.example.com/a.png"
	_, err := svc.UpdateProfile(context.Background(), 7, svc_identity.UpdateProfileRequest{AvatarURL: &avatar})
	require.NoError(t, err)
	require.Len(t, repo.upsertAvatarArgs, 1, "avatar must still be stored")
	require.Equal(t, []svc_contracts.UserUpdateFields{{}}, repo.updateFields, "no user column should be declared")
}

func TestChangePassword_OnlyDeclaresPasswordHash(t *testing.T) {
	user := &svc_contracts.User{ID: 7, Balance: 0.30}
	require.NoError(t, user.SetPassword("old-password"))
	repo := &mockUserRepo{getByIDUser: user}
	svc := svc_identity.NewUserService(repo, nil, nil, nil)

	err := svc.ChangePassword(context.Background(), 7, svc_identity.ChangePasswordRequest{
		CurrentPassword: "old-password",
		NewPassword:     "new-password",
	})
	require.NoError(t, err)
	require.Equal(t, []svc_contracts.UserUpdateFields{{PasswordHash: true}}, repo.updateFields)
}

func TestUpdateStatus_OnlyDeclaresStatus(t *testing.T) {
	repo := &mockUserRepo{getByIDUser: &svc_contracts.User{ID: 7, Balance: 0.30, Status: svc_contracts.StatusActive}}
	svc := svc_identity.NewUserService(repo, nil, nil, nil)

	require.NoError(t, svc.UpdateStatus(context.Background(), 7, svc_contracts.StatusDisabled))
	require.Equal(t, []svc_contracts.UserUpdateFields{{Status: true}}, repo.updateFields)
}
