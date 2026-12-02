package gateway

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_integrations "github.com/Wei-Shaw/sub2api/internal/service/integrations"
	http "net/http"
)

func (s *OpenAIGatewayService) SetPluginManager(manager *svc_integrations.PluginManager) {
	s.InternalPluginManager = manager
}

// doOpenAIUpstream 只在 OpenAI OAuth 能力绑定已启用时把真实请求交给插件。
// 插件返回标准 http.Response，响应解析、错误映射、SSE 和计费仍由现有核心链处理。
func (s *OpenAIGatewayService) DoOpenAIUpstream(request *http.Request, proxyURL string, account *svc_contracts.Account) (*http.Response, error) {
	if s.InternalPluginManager != nil {
		response, handled, err := s.InternalPluginManager.RoundTripOpenAIOAuth(request.Context(), request, proxyURL, account)
		if handled {
			return response, err
		}
	}
	return s.HttpUpstream.Do(request, proxyURL, account.ID, account.Concurrency)
}
