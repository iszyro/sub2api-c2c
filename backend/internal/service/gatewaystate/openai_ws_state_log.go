package gatewaystate

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

func LogOpenAIWSModeInfo(format string, args ...any) {
	logger.LegacyPrintf("service.openai_gateway", "[OpenAI WS Mode][openai_ws_mode=true] "+format, args...)
}
