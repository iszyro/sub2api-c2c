package orchestration

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	errorpolicy "github.com/Wei-Shaw/sub2api/internal/service/errorpolicy"
	gin "github.com/gin-gonic/gin"
)

func BindErrorPassthroughService(c *gin.Context, svc *svc_contracts.ErrorPassthroughService) {
	errorpolicy.BindErrorPassthroughService(c, svc)
}
