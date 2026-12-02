package identity

import (
	context "context"

	config "github.com/Wei-Shaw/sub2api/internal/config"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	ops "github.com/Wei-Shaw/sub2api/internal/service/ops"
	redis "github.com/redis/go-redis/v9"
)

type OpsAdminUserAdapter struct{ service *UserService }

func (a OpsAdminUserAdapter) GetFirstAdmin(ctx context.Context) (*ops.User, error) {
	u, err := a.service.GetFirstAdmin(ctx)
	return svc_contracts.OpsUserView(u), err
}

func NewOpsScheduledReportService(opsService *svc_contracts.OpsService, userService *UserService, emailService *svc_contracts.EmailService, redisClient *redis.Client, cfg *config.Config) *OpsScheduledReportService {
	var users ops.UserService
	if userService != nil {
		users = OpsAdminUserAdapter{service: userService}
	}
	return ops.NewOpsScheduledReportService(opsService, users, emailService, redisClient, cfg)
}
