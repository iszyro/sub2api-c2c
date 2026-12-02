//go:build unit

package accounttest_test

import (
	context "context"
	errors "errors"
	logger "github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	svc_accounttest "github.com/Wei-Shaw/sub2api/internal/service/accounttest"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	gin "github.com/gin-gonic/gin"
	require "github.com/stretchr/testify/require"
	zap "go.uber.org/zap"
	observer "go.uber.org/zap/zaptest/observer"
	httptest "net/http/httptest"
	strings "strings"
	testing "testing"
)

type accountTestLoggingRepo struct {
	svc_contracts.AccountRepository
	account *svc_contracts.Account
}

func (r *accountTestLoggingRepo) GetByID(context.Context, int64) (*svc_contracts.Account, error) {
	if r.account == nil {
		return nil, errors.New("missing")
	}
	return r.account, nil
}

func TestAccountTestFailureLogAttribution(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, background := range []bool{false, true} {
		for _, missing := range []bool{false, true} {
			core, logs := observer.New(zap.WarnLevel)
			ctx := logger.IntoContext(context.Background(), zap.New(core).With(zap.String("request_id", "req-test")))
			repo := &accountTestLoggingRepo{}
			if !missing {
				repo.account = &svc_contracts.Account{ID: 77, Platform: svc_contracts.PlatformAnthropic, Type: svc_contracts.AccountTypeAPIKey}
			}
			svc := &svc_accounttest.AccountTestService{InternalAccountRepo: repo}
			if background {
				result, err := svc.RunTestBackground(ctx, 77, "test-model")
				require.NoError(t, err)
				require.Equal(t, "failed", result.Status)
				require.NotEmpty(t, result.ErrorMessage)
			} else {
				rec := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(rec)
				c.Request = httptest.NewRequest("POST", "/accounts/77/test", nil).WithContext(ctx)
				err := svc.TestAccountConnection(c, 77, "test-model", "private prompt", "")
				require.Error(t, err)
				require.Contains(t, rec.Body.String(), `"type":"error"`)
			}
			entries := logs.FilterMessage("account_test.failed").All()
			require.Len(t, entries, 1)
			fields := entries[0].ContextMap()
			require.Equal(t, int64(77), fields["account_id"])
			require.Equal(t, "req-test", fields["request_id"])
			require.Equal(t, "test-model", fields["requested_model"])
			require.NotEmpty(t, fields["test_id"])
			if background {
				require.Equal(t, "background", fields["test_source"])
			} else {
				require.Equal(t, "http", fields["test_source"])
			}
			if !missing {
				require.Equal(t, svc_contracts.PlatformAnthropic, fields["platform"])
			}
			require.NotContains(t, fields, "prompt")
		}
	}
}

func TestAccountTestErrorLogRedaction(t *testing.T) {
	core, logs := observer.New(zap.WarnLevel)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/test", nil).WithContext(logger.IntoContext(context.Background(), zap.New(core)))
	svc_accounttest.InitAccountTestLogger(c, 1, "", "")
	message := `API returned 403: {"api_key":"secret-key","access_token":"secret-token","message":"denied"}`
	err := (&svc_accounttest.AccountTestService{}).SendErrorAndEnd(c, message)
	require.EqualError(t, err, message)
	entry := logs.FilterMessage("account_test.failed").All()[0]
	logged, ok := entry.ContextMap()["error"].(string)
	require.True(t, ok)
	require.NotContains(t, logged, "secret-key")
	require.NotContains(t, logged, "secret-token")
	require.Contains(t, logged, "denied")
	svc_accounttest.LogAccountTestError(c, strings.Repeat("x", 10000))
	last, ok := logs.All()[1].ContextMap()["error"].(string)
	require.True(t, ok)
	require.Less(t, len(last), 2100)
}
