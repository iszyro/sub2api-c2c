package gateway

import (
	context "context"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func (s *OpenAIGatewayService) CyberPolicyLogOnly(ctx context.Context, apiKey *svc_contracts.APIKey) bool {
	return s != nil && apiKey != nil && s.InternalSettingService.IsCyberPolicyUserAllowlisted(ctx, apiKey.UserID)
}
