//go:build unit

package identity_test

import (
	context "context"
	errors "errors"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	pagination "github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

type redeemCodeRepoStub struct {
	codesByCode map[string]*svc_contracts.RedeemCode
	useCalls    []struct {
		id     int64
		userID int64
	}
	updateCalls []*svc_contracts.RedeemCode
}

func (s *redeemCodeRepoStub) Create(context.Context, *svc_contracts.RedeemCode) error {
	panic("unexpected Create call")
}

func (s *redeemCodeRepoStub) CreateBatch(context.Context, []svc_contracts.RedeemCode) error {
	panic("unexpected CreateBatch call")
}

func (s *redeemCodeRepoStub) GetByID(context.Context, int64) (*svc_contracts.RedeemCode, error) {
	panic("unexpected GetByID call")
}

func (s *redeemCodeRepoStub) GetByCode(_ context.Context, code string) (*svc_contracts.RedeemCode, error) {
	if s.codesByCode == nil {
		return nil, svc_contracts.ErrRedeemCodeNotFound
	}
	redeemCode, ok := s.codesByCode[code]
	if !ok {
		return nil, svc_contracts.ErrRedeemCodeNotFound
	}
	cloned := *redeemCode
	return &cloned, nil
}

func (s *redeemCodeRepoStub) Update(_ context.Context, code *svc_contracts.RedeemCode) error {
	if code == nil {
		return nil
	}
	cloned := *code
	s.updateCalls = append(s.updateCalls, &cloned)
	if s.codesByCode == nil {
		s.codesByCode = make(map[string]*svc_contracts.RedeemCode)
	}
	s.codesByCode[cloned.Code] = &cloned
	return nil
}

func (s *redeemCodeRepoStub) BatchUpdate(context.Context, []int64, svc_contracts.RedeemCodeBatchUpdateFields) (int64, error) {
	panic("unexpected BatchUpdate call")
}

func (s *redeemCodeRepoStub) Delete(context.Context, int64) error {
	panic("unexpected Delete call")
}

func (s *redeemCodeRepoStub) Use(_ context.Context, id, userID int64) error {
	for code, redeemCode := range s.codesByCode {
		if redeemCode.ID != id {
			continue
		}
		now := time.Now().UTC()
		redeemCode.Status = svc_contracts.StatusUsed
		redeemCode.UsedBy = &userID
		redeemCode.UsedAt = &now
		s.codesByCode[code] = redeemCode
		s.useCalls = append(s.useCalls, struct {
			id     int64
			userID int64
		}{id: id, userID: userID})
		return nil
	}
	return svc_contracts.ErrRedeemCodeNotFound
}

func (s *redeemCodeRepoStub) List(context.Context, pagination.PaginationParams) ([]svc_contracts.RedeemCode, *pagination.PaginationResult, error) {
	panic("unexpected List call")
}

func (s *redeemCodeRepoStub) ListWithFilters(context.Context, pagination.PaginationParams, string, string, string) ([]svc_contracts.RedeemCode, *pagination.PaginationResult, error) {
	panic("unexpected ListWithFilters call")
}

func (s *redeemCodeRepoStub) ListByUser(context.Context, int64, int) ([]svc_contracts.RedeemCode, error) {
	panic("unexpected ListByUser call")
}

func (s *redeemCodeRepoStub) ListByUserPaginated(context.Context, int64, pagination.PaginationParams, string) ([]svc_contracts.RedeemCode, *pagination.PaginationResult, error) {
	panic("unexpected ListByUserPaginated call")
}

func (s *redeemCodeRepoStub) SumPositiveBalanceByUser(context.Context, int64) (float64, error) {
	panic("unexpected SumPositiveBalanceByUser call")
}

func newOAuthEmailFlowAuthService(
	userRepo svc_contracts.UserRepository,
	redeemRepo svc_contracts.RedeemCodeRepository,
	refreshTokenCache svc_identity.RefreshTokenCache,
	settings map[string]string,
	emailCache svc_contracts.EmailCache,
	quotaRepo svc_contracts.UserPlatformQuotaRepository, // 新增
) *svc_identity.AuthService {
	cfg := &config.Config{
		JWT: config.JWTConfig{
			Secret:                   "test-secret",
			ExpireHour:               1,
			AccessTokenExpireMinutes: 60,
			RefreshTokenExpireDays:   7,
		},
		Default: config.DefaultConfig{
			UserBalance:     3.5,
			UserConcurrency: 2,
		},
	}

	settingService := svc_settings.NewSettingService(&settingRepoStub{values: settings}, cfg)
	emailService := svc_orchestration.NewEmailService(&settingRepoStub{values: settings}, emailCache)

	return svc_identity.NewAuthService(
		nil,
		userRepo,
		redeemRepo,
		refreshTokenCache,
		cfg,
		settingService,
		emailService,
		nil,
		nil,
		nil,
		nil,
		nil,
		quotaRepo, // 替换原来的 nil
	)
}

func TestRegisterOAuthEmailAccountRollsBackCreatedUserWhenTokenPairGenerationFails(t *testing.T) {
	userRepo := &userRepoStub{nextID: 42}
	redeemRepo := &redeemCodeRepoStub{
		codesByCode: map[string]*svc_contracts.RedeemCode{
			"INVITE123": {
				ID:     7,
				Code:   "INVITE123",
				Type:   svc_contracts.RedeemTypeInvitation,
				Status: svc_contracts.StatusUnused,
			},
		},
	}
	emailCache := &emailCacheStub{
		data: &svc_identity.VerificationCodeData{
			Code:      "246810",
			Attempts:  0,
			CreatedAt: time.Now().UTC(),
			ExpiresAt: time.Now().UTC().Add(15 * time.Minute),
		},
	}
	authService := newOAuthEmailFlowAuthService(
		userRepo,
		redeemRepo,
		nil,
		map[string]string{
			svc_contracts.SettingKeyRegistrationEnabled:   "true",
			svc_contracts.SettingKeyInvitationCodeEnabled: "true",
			svc_contracts.SettingKeyEmailVerifyEnabled:    "true",
		},
		emailCache,
		nil,
	)

	tokenPair, user, err := authService.RegisterOAuthEmailAccount(
		context.Background(),
		"fresh@example.com",
		"secret-123",
		"246810",
		"INVITE123",
		"oidc",
	)

	require.Nil(t, tokenPair)
	require.Nil(t, user)
	require.Error(t, err)
	require.Contains(t, err.Error(), "generate token pair")
	require.Equal(t, []int64{42}, userRepo.deletedIDs)
	require.Len(t, userRepo.created, 1)
	require.Empty(t, redeemRepo.useCalls)
	require.Empty(t, redeemRepo.updateCalls)
}

func TestRegisterOAuthEmailAccount_NonWhitelistDomainLimit(t *testing.T) {
	userRepo := &userRepoStub{domainCounts: map[string]int{"custom.example": 1}}
	authService := newOAuthEmailFlowAuthService(
		userRepo,
		&redeemCodeRepoStub{},
		&refreshTokenCacheStub{},
		map[string]string{
			svc_contracts.SettingKeyRegistrationEnabled:                 "true",
			svc_contracts.SettingKeyRegistrationEmailSuffixWhitelist:    `["@example.com"]`,
			svc_contracts.SettingKeyRegistrationEmailDomainQuotaEnabled: "true",
		},
		&emailCacheStub{data: &svc_identity.VerificationCodeData{
			Code:      "246810",
			CreatedAt: time.Now().UTC(),
			ExpiresAt: time.Now().UTC().Add(15 * time.Minute),
		}},
		nil,
	)

	_, _, err := authService.RegisterOAuthEmailAccount(
		context.Background(),
		"second@custom.example",
		"secret-123",
		"246810",
		"",
		"oidc",
	)

	require.ErrorIs(t, err, svc_contracts.ErrEmailDomainRegistrationLimit)
}

func TestRegisterVerifiedOAuthEmailAccount_NonWhitelistDomainLimit(t *testing.T) {
	userRepo := &userRepoStub{domainCounts: map[string]int{"custom.example": 1}}
	authService := newOAuthEmailFlowAuthService(
		userRepo,
		nil,
		&refreshTokenCacheStub{},
		map[string]string{
			svc_contracts.SettingKeyRegistrationEnabled:                 "true",
			svc_contracts.SettingKeyRegistrationEmailSuffixWhitelist:    `["@example.com"]`,
			svc_contracts.SettingKeyRegistrationEmailDomainQuotaEnabled: "true",
		},
		&emailCacheStub{},
		nil,
	)

	_, _, err := authService.RegisterVerifiedOAuthEmailAccount(
		context.Background(),
		"second@custom.example",
		"secret-123",
		"",
		"oidc",
	)

	require.ErrorIs(t, err, svc_contracts.ErrEmailDomainRegistrationLimit)
}

func TestSendPendingOAuthVerifyCode_NonWhitelistDomainLimit(t *testing.T) {
	userRepo := &userRepoStub{domainCounts: map[string]int{"custom.example": 1}}
	authService := newOAuthEmailFlowAuthService(
		userRepo,
		nil,
		nil,
		map[string]string{
			svc_contracts.SettingKeyRegistrationEnabled:                 "true",
			svc_contracts.SettingKeyRegistrationEmailSuffixWhitelist:    `["@example.com"]`,
			svc_contracts.SettingKeyRegistrationEmailDomainQuotaEnabled: "true",
		},
		&emailCacheStub{},
		nil,
	)

	_, err := authService.SendPendingOAuthVerifyCode(context.Background(), "second@custom.example")
	require.ErrorIs(t, err, svc_contracts.ErrEmailDomainRegistrationLimit)
}

// 域名限量注册开关默认关闭：白名单外域名在 pending OAuth 发码阶段即被严格拒绝。
func TestSendPendingOAuthVerifyCode_NonWhitelistDomainRejectedWhenQuotaDisabled(t *testing.T) {
	userRepo := &userRepoStub{domainCounts: map[string]int{"custom.example": 0}}
	authService := newOAuthEmailFlowAuthService(
		userRepo,
		nil,
		nil,
		map[string]string{
			svc_contracts.SettingKeyRegistrationEnabled:              "true",
			svc_contracts.SettingKeyRegistrationEmailSuffixWhitelist: `["@example.com"]`,
		},
		&emailCacheStub{},
		nil,
	)

	_, err := authService.SendPendingOAuthVerifyCode(context.Background(), "first@custom.example")
	require.ErrorIs(t, err, svc_contracts.ErrEmailSuffixNotAllowed)
}

func TestSendPendingOAuthVerifyCode_NilServiceReturnsUnavailable(t *testing.T) {
	var authService *svc_identity.AuthService

	_, err := authService.SendPendingOAuthVerifyCode(context.Background(), "fresh@example.com")

	require.ErrorIs(t, err, svc_contracts.ErrServiceUnavailable)
}

func TestRegisterOAuthEmailAccountSetsNormalizedSignupSourceOnCreatedUser(t *testing.T) {
	userRepo := &userRepoStub{nextID: 42}
	emailCache := &emailCacheStub{
		data: &svc_identity.VerificationCodeData{
			Code:      "246810",
			Attempts:  0,
			CreatedAt: time.Now().UTC(),
			ExpiresAt: time.Now().UTC().Add(15 * time.Minute),
		},
	}
	authService := newOAuthEmailFlowAuthService(
		userRepo,
		&redeemCodeRepoStub{},
		&refreshTokenCacheStub{},
		map[string]string{
			svc_contracts.SettingKeyRegistrationEnabled: "true",
			svc_contracts.SettingKeyEmailVerifyEnabled:  "true",
		},
		emailCache,
		nil,
	)

	tokenPair, user, err := authService.RegisterOAuthEmailAccount(
		context.Background(),
		"fresh@example.com",
		"secret-123",
		"246810",
		"",
		" OIDC ",
	)

	require.NoError(t, err)
	require.NotNil(t, tokenPair)
	require.NotNil(t, user)
	require.Len(t, userRepo.created, 1)
	require.Equal(t, "oidc", userRepo.created[0].SignupSource)
}

func TestRegisterOAuthEmailAccountKeepsGitHubAndGoogleSignupSource(t *testing.T) {
	tests := []struct {
		name         string
		email        string
		signupSource string
		want         string
	}{
		{
			name:         "github",
			email:        "github@example.com",
			signupSource: " GitHub ",
			want:         "github",
		},
		{
			name:         "google",
			email:        "google@example.com",
			signupSource: " Google ",
			want:         "google",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := &userRepoStub{nextID: 43}
			emailCache := &emailCacheStub{
				data: &svc_identity.VerificationCodeData{
					Code:      "246810",
					Attempts:  0,
					CreatedAt: time.Now().UTC(),
					ExpiresAt: time.Now().UTC().Add(15 * time.Minute),
				},
			}
			authService := newOAuthEmailFlowAuthService(
				userRepo,
				&redeemCodeRepoStub{},
				&refreshTokenCacheStub{},
				map[string]string{
					svc_contracts.SettingKeyRegistrationEnabled: "true",
					svc_contracts.SettingKeyEmailVerifyEnabled:  "true",
				},
				emailCache,
				nil,
			)

			tokenPair, user, err := authService.RegisterOAuthEmailAccount(
				context.Background(),
				tt.email,
				"secret-123",
				"246810",
				"",
				tt.signupSource,
			)

			require.NoError(t, err)
			require.NotNil(t, tokenPair)
			require.NotNil(t, user)
			require.Len(t, userRepo.created, 1)
			require.Equal(t, tt.want, userRepo.created[0].SignupSource)
		})
	}
}

func TestRegisterOAuthEmailAccountFallsBackUnknownSignupSourceToEmail(t *testing.T) {
	userRepo := &userRepoStub{nextID: 43}
	emailCache := &emailCacheStub{
		data: &svc_identity.VerificationCodeData{
			Code:      "246810",
			Attempts:  0,
			CreatedAt: time.Now().UTC(),
			ExpiresAt: time.Now().UTC().Add(15 * time.Minute),
		},
	}
	authService := newOAuthEmailFlowAuthService(
		userRepo,
		&redeemCodeRepoStub{},
		&refreshTokenCacheStub{},
		map[string]string{
			svc_contracts.SettingKeyRegistrationEnabled: "true",
			svc_contracts.SettingKeyEmailVerifyEnabled:  "true",
		},
		emailCache,
		nil,
	)

	tokenPair, user, err := authService.RegisterOAuthEmailAccount(
		context.Background(),
		"fallback@example.com",
		"secret-123",
		"246810",
		"",
		"unknown-provider",
	)

	require.NoError(t, err)
	require.NotNil(t, tokenPair)
	require.NotNil(t, user)
	require.Len(t, userRepo.created, 1)
	require.Equal(t, "email", userRepo.created[0].SignupSource)
}

func TestRollbackOAuthEmailAccountCreationRestoresInvitationUsage(t *testing.T) {
	userRepo := &userRepoStub{}
	redeemRepo := &redeemCodeRepoStub{
		codesByCode: map[string]*svc_contracts.RedeemCode{
			"INVITE123": {
				ID:     7,
				Code:   "INVITE123",
				Type:   svc_contracts.RedeemTypeInvitation,
				Status: svc_contracts.StatusUsed,
				UsedBy: func() *int64 {
					v := int64(42)
					return &v
				}(),
				UsedAt: func() *time.Time {
					v := time.Now().UTC()
					return &v
				}(),
			},
		},
	}
	authService := newOAuthEmailFlowAuthService(
		userRepo,
		redeemRepo,
		&refreshTokenCacheStub{},
		map[string]string{
			svc_contracts.SettingKeyRegistrationEnabled:   "true",
			svc_contracts.SettingKeyInvitationCodeEnabled: "true",
		},
		&emailCacheStub{},
		nil,
	)

	err := authService.RollbackOAuthEmailAccountCreation(context.Background(), 42, "INVITE123")

	require.NoError(t, err)
	require.Equal(t, []int64{42}, userRepo.deletedIDs)
	require.Len(t, redeemRepo.updateCalls, 1)
	require.Equal(t, svc_contracts.StatusUnused, redeemRepo.updateCalls[0].Status)
	require.Nil(t, redeemRepo.updateCalls[0].UsedBy)
	require.Nil(t, redeemRepo.updateCalls[0].UsedAt)
}

func TestRollbackOAuthEmailAccountCreationPropagatesDeleteError(t *testing.T) {
	userRepo := &userRepoStub{deleteErr: errors.New("delete failed")}
	authService := newOAuthEmailFlowAuthService(
		userRepo,
		&redeemCodeRepoStub{},
		&refreshTokenCacheStub{},
		map[string]string{
			svc_contracts.SettingKeyRegistrationEnabled: "true",
		},
		&emailCacheStub{},
		nil,
	)

	err := authService.RollbackOAuthEmailAccountCreation(context.Background(), 42, "")

	require.Error(t, err)
	require.Contains(t, err.Error(), "delete created oauth user")
}

func TestFinalizeOAuthEmailAccount_SnapshotsPlatformQuotaDefaults(t *testing.T) {
	userRepo := &userRepoStub{nextID: 99}
	quotaRepo := &userPlatformQuotaRepoStub{}

	authService := newOAuthEmailFlowAuthService(
		userRepo,
		nil,
		&refreshTokenCacheStub{},
		map[string]string{
			svc_contracts.SettingKeyRegistrationEnabled:  "true",
			svc_contracts.SettingKeyEmailVerifyEnabled:   "true",
			svc_settings.SettingKeyDefaultPlatformQuotas: `{"anthropic": {"daily": 5.5}}`,
		},
		&emailCacheStub{},
		quotaRepo,
	)

	user := &svc_contracts.User{
		ID:           99,
		Email:        "newuser@example.com",
		Role:         svc_contracts.RoleUser,
		Status:       svc_contracts.StatusActive,
		SignupSource: "oidc",
	}

	err := authService.FinalizeOAuthEmailAccount(
		context.Background(),
		user,
		"",
		"oidc",
		"",
	)

	require.NoError(t, err)

	require.Len(t, quotaRepo.bulkInsertCalls, 1, "snapshotPlatformQuotaDefaults must call BulkInsertInitial once on successful OAuth signup")

	records := quotaRepo.bulkInsertCalls[0]
	require.Len(t, records, 1, "only platforms with a configured limit get a row")
	var anthropicRecord *svc_contracts.UserPlatformQuotaRecord
	for i := range records {
		if records[i].Platform == "anthropic" {
			anthropicRecord = &records[i]
			break
		}
	}
	require.NotNil(t, anthropicRecord, "expected anthropic platform record")
	require.Equal(t, int64(99), anthropicRecord.UserID)
	require.NotNil(t, anthropicRecord.DailyLimitUSD)
	require.InDelta(t, 5.5, *anthropicRecord.DailyLimitUSD, 0.0001)
}
