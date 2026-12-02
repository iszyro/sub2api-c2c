package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type ResourceHandler struct {
	resources        *service.ResourceService
	claudeOAuth      *service.OAuthService
	openaiOAuth      *service.OpenAIOAuthService
	geminiOAuth      *service.GeminiOAuthService
	antigravityOAuth *service.AntigravityOAuthService
	grokOAuth        *service.GrokOAuthService
}

func NewResourceHandler(resources *service.ResourceService, groups service.GroupRepository, tester *service.AccountTestService, claude *service.OAuthService, openai *service.OpenAIOAuthService, gemini *service.GeminiOAuthService, ag *service.AntigravityOAuthService, grok *service.GrokOAuthService, authCache service.APIKeyAuthCacheInvalidator) *ResourceHandler {
	resources.SetAccountTester(tester)
	resources.SetGroupRepository(groups)
	resources.SetGroupAuthCacheInvalidator(authCache)
	return &ResourceHandler{resources: resources, claudeOAuth: claude, openaiOAuth: openai, geminiOAuth: gemini, antigravityOAuth: ag, grokOAuth: grok}
}

// Explicit allowlist: no credential, account extra, proxy, or upstream error data.
type resourceView struct {
	GroupIDs      []int64    `json:"group_ids"`
	AllowedModels any        `json:"allowed_models,omitempty"`
	ID            int64      `json:"id"`
	Name          string     `json:"name"`
	Type          string     `json:"type"`
	Platform      string     `json:"platform"`
	Source        string     `json:"source"`
	Status        string     `json:"status"`
	CreatedAt     time.Time  `json:"created_at"`
	LastUsedAt    *time.Time `json:"last_used_at"`
}

func resourceDTO(a *service.Account) resourceView {
	status := a.Status
	if status == service.StatusActive && !a.Schedulable {
		status = "paused"
	}
	return resourceView{AllowedModels: a.Extra["resource_allowed_models"], Type: a.Type, GroupIDs: a.GroupIDs, ID: a.ID, Name: a.Name, Platform: a.Platform, Source: "user", Status: status, CreatedAt: a.CreatedAt, LastUsedAt: a.LastUsedAt}
}

func resourceSubject(c *gin.Context, requireID bool) (int64, int64, bool) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return 0, 0, false
	}
	var id int64
	if requireID {
		var err error
		id, err = strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			response.BadRequest(c, "Invalid resource ID")
			return 0, 0, false
		}
	}
	return subject.UserID, id, true
}

func (h *ResourceHandler) List(c *gin.Context) {
	userID, _, ok := resourceSubject(c, false)
	if !ok {
		return
	}
	rows, err := h.resources.List(c.Request.Context(), userID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out := make([]resourceView, 0, len(rows))
	for i := range rows {
		out = append(out, resourceDTO(&rows[i]))
	}
	response.Success(c, out)
}

func (h *ResourceHandler) Create(c *gin.Context) {
	userID, _, ok := resourceSubject(c, false)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256<<10)
	var req service.ResourceCreateInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Name, platform and valid credentials are required")
		return
	}
	if req.RateMultiplier != nil && *req.RateMultiplier != 1 {
		response.BadRequest(c, "Account cost multipliers cannot be configured by users")
		return
	}
	a, err := h.resources.CreateWithInput(c.Request.Context(), userID, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, resourceDTO(a))
}

func (h *ResourceHandler) Verify(c *gin.Context) {
	userID, id, ok := resourceSubject(c, true)
	if !ok {
		return
	}
	if err := h.resources.Verify(c.Request.Context(), userID, id); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"verified": true})
}

func (h *ResourceHandler) UpdateState(c *gin.Context) {
	userID, id, ok := resourceSubject(c, true)
	if !ok {
		return
	}
	var req struct {
		State string `json:"state" binding:"required,oneof=active paused revoked"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid resource state")
		return
	}
	if err := h.resources.SetState(c.Request.Context(), userID, id, req.State); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"state": req.State})
}

func (h *ResourceHandler) Delete(c *gin.Context) {
	userID, id, ok := resourceSubject(c, true)
	if !ok {
		return
	}
	if err := h.resources.SetState(c.Request.Context(), userID, id, "deleted"); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

func (h *ResourceHandler) ListGroups(c *gin.Context) {
	userID, _, ok := resourceSubject(c, false)
	if !ok {
		return
	}
	groups, err := h.resources.ListGroups(c.Request.Context(), userID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	counts, countErr := h.resources.GroupCounts(c.Request.Context(), userID)
	if countErr != nil {
		response.ErrorFrom(c, countErr)
		return
	}
	type ownGroupView struct {
		dto.Group
		AccountCount int64 `json:"account_count"`
		KeyCount     int64 `json:"key_count"`
	}
	out := make([]ownGroupView, 0, len(groups))
	for i := range groups {
		out = append(out, ownGroupView{Group: *dto.GroupFromService(&groups[i]), AccountCount: counts[groups[i].ID].AccountCount, KeyCount: counts[groups[i].ID].KeyCount})
	}
	response.Success(c, out)
}
func (h *ResourceHandler) CreateGroup(c *gin.Context) {
	userID, _, ok := resourceSubject(c, false)
	if !ok {
		return
	}
	var req struct {
		Name           string   `json:"name" binding:"required,max=100"`
		Platform       string   `json:"platform" binding:"required"`
		RateMultiplier *float64 `json:"rate_multiplier" binding:"omitempty,gte=0"`
	}
	if c.ShouldBindJSON(&req) != nil {
		response.BadRequest(c, "Group name and platform are required")
		return
	}
	rate := 0.0
	if req.RateMultiplier != nil {
		rate = *req.RateMultiplier
	}
	group, err := h.resources.CreateGroup(c.Request.Context(), userID, req.Name, req.Platform, rate)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.GroupFromService(group))
}
func (h *ResourceHandler) AssignGroup(c *gin.Context) {
	userID, id, ok := resourceSubject(c, true)
	if !ok {
		return
	}
	var req struct {
		GroupID int64 `json:"group_id" binding:"required,gt=0"`
	}
	if c.ShouldBindJSON(&req) != nil {
		response.BadRequest(c, "Group is required")
		return
	}
	if err := h.resources.AssignGroup(c.Request.Context(), userID, id, req.GroupID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"updated": true})
}

func (h *ResourceHandler) RenameGroup(c *gin.Context) {
	userID, id, ok := resourceSubject(c, true)
	if !ok {
		return
	}
	var req struct {
		Name           string   `json:"name" binding:"required,max=100"`
		RateMultiplier *float64 `json:"rate_multiplier" binding:"omitempty,gte=0"`
	}
	if c.ShouldBindJSON(&req) != nil {
		response.BadRequest(c, "Group name is required")
		return
	}
	group, err := h.resources.UpdateGroup(c.Request.Context(), userID, id, req.Name, req.RateMultiplier)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, dto.GroupFromService(group))
}
func (h *ResourceHandler) DeleteGroup(c *gin.Context) {
	userID, id, ok := resourceSubject(c, true)
	if !ok {
		return
	}
	if err := h.resources.DeleteGroup(c.Request.Context(), userID, id); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}
