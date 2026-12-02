package gateway

import (
	gatewaystate "github.com/Wei-Shaw/sub2api/internal/service/gatewaystate"
	gin "github.com/gin-gonic/gin"
)

type OpenAIClientTransport = gatewaystate.OpenAIClientTransport

const OpenAIClientTransportUnknown = gatewaystate.OpenAIClientTransportUnknown

const OpenAIClientTransportHTTP = gatewaystate.OpenAIClientTransportHTTP

const OpenAIClientTransportWS = gatewaystate.OpenAIClientTransportWS

const OpenAIClientTransportContextKey = gatewaystate.OpenAIClientTransportContextKey

func SetOpenAIClientTransport(c *gin.Context, transport OpenAIClientTransport) {
	gatewaystate.SetOpenAIClientTransport(c, transport)
}

func GetOpenAIClientTransport(c *gin.Context) OpenAIClientTransport {
	return gatewaystate.GetOpenAIClientTransport(c)
}
