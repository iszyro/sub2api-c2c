package gateway

import (
	imagekeepalive "github.com/Wei-Shaw/sub2api/internal/service/imagekeepalive"
	gin "github.com/gin-gonic/gin"
	time "time"
)

func StartOpenAIImagesJSONKeepalive(c *gin.Context, interval time.Duration) func() {
	return imagekeepalive.StartOpenAIImagesJSONKeepalive(c, interval)
}

func StopOpenAIImagesJSONKeepaliveCommitted(c *gin.Context) bool {
	return imagekeepalive.StopOpenAIImagesJSONKeepaliveCommitted(c)
}

func OpenAIImagesJSONKeepalivePresent(c *gin.Context) bool {
	return imagekeepalive.OpenAIImagesJSONKeepalivePresent(c)
}

func OpenAIImagesJSONKeepaliveAdjustedWrittenSize(c *gin.Context) int {
	return imagekeepalive.OpenAIImagesJSONKeepaliveAdjustedWrittenSize(c)
}

func OpenAIImagesJSONKeepaliveStarted(c *gin.Context) bool {
	return imagekeepalive.OpenAIImagesJSONKeepaliveStarted(c)
}
