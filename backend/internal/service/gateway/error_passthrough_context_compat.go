package gateway

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	errorpolicy "github.com/Wei-Shaw/sub2api/internal/service/errorpolicy"
	gin "github.com/gin-gonic/gin"
)

func getBoundErrorPassthroughService(c *gin.Context) *svc_contracts.ErrorPassthroughService {
	return errorpolicy.GetBoundErrorPassthroughService(c)
}
