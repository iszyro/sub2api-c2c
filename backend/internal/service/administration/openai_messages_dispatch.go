package administration

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func SanitizeGroupMessagesDispatchFields(g *svc_contracts.Group) {
	if g == nil || g.Platform == svc_contracts.PlatformOpenAI {
		return
	}
	if g.Platform != svc_contracts.PlatformComposite {
		g.AllowMessagesDispatch = false
	}
	g.DefaultMappedModel = ""
	g.MessagesDispatchModelConfig = svc_contracts.OpenAIMessagesDispatchModelConfig{}
}
