//go:build unit

package identity_test

import (
	context "context"
	errors "errors"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_identity "github.com/Wei-Shaw/sub2api/internal/service/identity"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

type tencentCaptchaVerifierStub struct {
	response    *svc_identity.TencentCaptchaVerifyResponse
	err         error
	calls       int
	proof       svc_identity.TencentCaptchaProof
	remoteIP    string
	credentials svc_identity.TencentCaptchaCredentials
}

func (s *tencentCaptchaVerifierStub) VerifyTicket(_ context.Context, credentials svc_identity.TencentCaptchaCredentials, proof svc_identity.TencentCaptchaProof, remoteIP string) (*svc_identity.TencentCaptchaVerifyResponse, error) {
	s.calls++
	s.credentials = credentials
	s.proof = proof
	s.remoteIP = remoteIP
	return s.response, s.err
}

func newTencentCaptchaTestService(verifier svc_identity.TencentCaptchaVerifier) *svc_identity.TencentCaptchaService {
	return newTencentCaptchaTestServiceWithRegion(verifier, "")
}

func newTencentCaptchaTestServiceWithRegion(verifier svc_identity.TencentCaptchaVerifier, region string) *svc_identity.TencentCaptchaService {
	values := map[string]string{
		svc_contracts.SettingKeyTencentCaptchaEnabled:        "true",
		svc_contracts.SettingKeyTencentCaptchaAppID:          "123456789",
		svc_contracts.SettingKeyTencentCaptchaAppSecretKey:   "app-secret",
		svc_contracts.SettingKeyTencentCaptchaCloudSecretID:  "cloud-secret-id",
		svc_contracts.SettingKeyTencentCaptchaCloudSecretKey: "cloud-secret-key",
	}
	if region != "" {
		values[svc_contracts.SettingKeyTencentCaptchaRegion] = region
	}
	settings := svc_settings.NewSettingService(&settingPublicRepoStub{values: values}, &config.Config{})
	return svc_identity.NewTencentCaptchaService(settings, verifier)
}

// 站点决定服务端票据校验接入点：国际站账号的密钥在国内站接入点上无法通过鉴权，
// 因此这条映射一旦错位，国际站验证码会整体失效。
func TestTencentCaptchaServiceRoutesVerifyEndpointByRegion(t *testing.T) {
	cases := []struct {
		name         string
		region       string
		wantEndpoint string
	}{
		{"未配置回落中国站", "", "captcha.tencentcloudapi.com"},
		{"中国站", svc_contracts.TencentCaptchaRegionCN, "captcha.tencentcloudapi.com"},
		{"国际站", svc_contracts.TencentCaptchaRegionINTL, "captcha.intl.tencentcloudapi.com"},
		{"非法值回落中国站", "sgp", "captcha.tencentcloudapi.com"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			verifier := &tencentCaptchaVerifierStub{response: &svc_identity.TencentCaptchaVerifyResponse{CaptchaCode: 1}}
			svc := newTencentCaptchaTestServiceWithRegion(verifier, tc.region)

			require.NoError(t, svc.VerifyTicket(context.Background(), "ticket", "@rand", "203.0.113.10"))
			require.Equal(t, tc.wantEndpoint, verifier.credentials.Endpoint)
		})
	}
}

func TestTencentCaptchaServiceAcceptsCaptchaCodeOne(t *testing.T) {
	verifier := &tencentCaptchaVerifierStub{response: &svc_identity.TencentCaptchaVerifyResponse{CaptchaCode: 1}}
	svc := newTencentCaptchaTestService(verifier)

	err := svc.VerifyTicket(context.Background(), "ticket", "@rand", "203.0.113.10")

	require.NoError(t, err)
	require.Equal(t, 1, verifier.calls)
	require.Equal(t, svc_identity.TencentCaptchaProof{Ticket: "ticket", Randstr: "@rand"}, verifier.proof)
	require.Equal(t, "203.0.113.10", verifier.remoteIP)
}

func TestTencentCaptchaServiceRejectsDisasterRecoveryTicketWithoutCallingVerifier(t *testing.T) {
	verifier := &tencentCaptchaVerifierStub{response: &svc_identity.TencentCaptchaVerifyResponse{CaptchaCode: 1}}
	svc := newTencentCaptchaTestService(verifier)

	err := svc.VerifyTicket(context.Background(), "trerror_1001_123456789_1", "@rand", "203.0.113.10")

	require.ErrorIs(t, err, svc_identity.ErrTencentCaptchaVerificationFailed)
	require.Zero(t, verifier.calls)
}

func TestTencentCaptchaServiceRejectsEveryNonOneCode(t *testing.T) {
	for _, code := range []int64{0, 7, 8, 9, 15, 16, 21, 100} {
		t.Run(string(rune(code)), func(t *testing.T) {
			verifier := &tencentCaptchaVerifierStub{response: &svc_identity.TencentCaptchaVerifyResponse{CaptchaCode: code}}
			svc := newTencentCaptchaTestService(verifier)

			err := svc.VerifyTicket(context.Background(), "ticket", "@rand", "203.0.113.10")

			require.ErrorIs(t, err, svc_identity.ErrTencentCaptchaVerificationFailed)
		})
	}
}

func TestTencentCaptchaServiceFailsClosedOnVerifierError(t *testing.T) {
	verifier := &tencentCaptchaVerifierStub{err: errors.New("sdk unavailable")}
	svc := newTencentCaptchaTestService(verifier)

	err := svc.VerifyTicket(context.Background(), "ticket", "@rand", "203.0.113.10")

	require.Error(t, err)
	require.ErrorIs(t, err, svc_identity.ErrTencentCaptchaVerificationFailed)
}

func TestTencentCaptchaServiceRejectsIncompleteConfiguration(t *testing.T) {
	settings := svc_settings.NewSettingService(&settingPublicRepoStub{values: map[string]string{
		svc_contracts.SettingKeyTencentCaptchaEnabled: "true",
		svc_contracts.SettingKeyTencentCaptchaAppID:   "123456789",
	}}, &config.Config{})
	verifier := &tencentCaptchaVerifierStub{response: &svc_identity.TencentCaptchaVerifyResponse{CaptchaCode: 1}}
	svc := svc_identity.NewTencentCaptchaService(settings, verifier)

	err := svc.VerifyTicket(context.Background(), "ticket", "@rand", "203.0.113.10")

	require.ErrorIs(t, err, svc_identity.ErrTencentCaptchaNotConfigured)
	require.Zero(t, verifier.calls)
}

func TestTencentCaptchaServiceFailsClosedOnSettingsReadError(t *testing.T) {
	settings := svc_settings.NewSettingService(&settingPublicRepoStub{err: errors.New("settings unavailable")}, &config.Config{})
	verifier := &tencentCaptchaVerifierStub{response: &svc_identity.TencentCaptchaVerifyResponse{CaptchaCode: 1}}
	svc := svc_identity.NewTencentCaptchaService(settings, verifier)

	err := svc.VerifyTicket(context.Background(), "ticket", "@rand", "203.0.113.10")

	require.ErrorIs(t, err, svc_contracts.ErrServiceUnavailable)
	require.Zero(t, verifier.calls)
}
