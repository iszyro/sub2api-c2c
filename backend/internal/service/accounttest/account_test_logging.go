package accounttest

import (
	logger "github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	logredact "github.com/Wei-Shaw/sub2api/internal/util/logredact"
	gin "github.com/gin-gonic/gin"
	uuid "github.com/google/uuid"
	zap "go.uber.org/zap"
)

const accountTestBackgroundKey = "account_test_background"

// Bind attribution before lookup so missing accounts are identifiable too. The
// request logger retains HTTP request IDs or the caller's background correlation.
func InitAccountTestLogger(c *gin.Context, accountID int64, modelID, mode string) {
	source := "http"
	if c.GetBool(accountTestBackgroundKey) {
		source = "background"
	}
	ctx := c.Request.Context()
	l := logger.FromContext(ctx).With(
		zap.String("component", "service.account_test"),
		zap.Int64("account_id", accountID),
		zap.String("test_id", uuid.NewString()),
		zap.String("test_source", source),
		zap.String("requested_model", modelID),
		zap.String("test_mode", NormalizeAccountTestMode(mode)),
	)
	c.Request = c.Request.WithContext(logger.IntoContext(ctx, l))
}

func bindAccountTestPlatform(c *gin.Context, account *svc_contracts.Account) {
	ctx := c.Request.Context()
	l := logger.FromContext(ctx).With(
		zap.String("platform", account.Platform),
		zap.String("account_type", account.Type),
	)
	c.Request = c.Request.WithContext(logger.IntoContext(ctx, l))
}

func LogAccountTestError(c *gin.Context, message string) {
	// Redact known credential fields before bounding text; truncating first can
	// cut a quoted credential in half and prevent the redactor from matching it.
	message = logredact.RedactText(message, "api_key", "authorization")
	logger.FromContext(c.Request.Context()).Warn("account_test.failed",
		zap.String("error", svc_contracts.TruncateString(message, 2048)),
	)
}
