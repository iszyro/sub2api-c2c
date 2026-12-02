package handler

import (
	"encoding/json"
	"net/url"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type resourceOAuthGrant struct {
	GroupID       *int64    `json:"group_id"`
	Name          string    `json:"name"`
	Platform      string    `json:"platform"`
	SessionID     string    `json:"session_id"`
	State         string    `json:"state"`
	RedirectURI   string    `json:"redirect_uri"`
	OAuthType     string    `json:"oauth_type"`
	TestModel     string    `json:"test_model"`
	AllowedModels *[]string `json:"allowed_models,omitempty"`
}

func (h *ResourceHandler) Platforms(c *gin.Context) { response.Success(c, service.ResourcePlatforms()) }

func (h *ResourceHandler) StartOAuth(c *gin.Context) {
	userID, _, ok := resourceSubject(c, false)
	if !ok {
		return
	}
	var req struct {
		GroupID       *int64    `json:"group_id"`
		Name          string    `json:"name" binding:"required,max=100"`
		Platform      string    `json:"platform" binding:"required"`
		RedirectURI   string    `json:"redirect_uri" binding:"max=2000"`
		OAuthType     string    `json:"oauth_type"`
		TestModel     string    `json:"test_model" binding:"max=200"`
		AllowedModels *[]string `json:"allowed_models"`
	}
	if c.ShouldBindJSON(&req) != nil {
		response.BadRequest(c, "Invalid OAuth request")
		return
	}
	allowedModels, modelErr := h.resources.NormalizeAllowedModels(req.AllowedModels)
	if modelErr != nil {
		response.BadRequest(c, "Select between 1 and 200 valid model IDs")
		return
	}
	if req.GroupID == nil {
		response.BadRequest(c, "Group is required")
		return
	}
	if err := h.resources.ValidateGroup(c.Request.Context(), userID, *req.GroupID, req.Platform); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if req.OAuthType == "" {
		req.OAuthType = "code_assist"
	}
	if req.OAuthType != "code_assist" && req.OAuthType != "google_one" && req.OAuthType != "ai_studio" {
		response.BadRequest(c, "Invalid Gemini OAuth type")
		return
	}
	grant := resourceOAuthGrant{Name: req.Name, Platform: req.Platform, RedirectURI: req.RedirectURI, OAuthType: req.OAuthType, TestModel: req.TestModel, AllowedModels: allowedModels, GroupID: req.GroupID}
	ctx := c.Request.Context()
	var authURL string
	var err error
	switch req.Platform {
	case service.PlatformOpenAI:
		var result *service.OpenAIAuthURLResult
		result, err = h.openaiOAuth.GenerateAuthURL(ctx, nil, req.RedirectURI, req.Platform)
		if err == nil {
			authURL, grant.SessionID = result.AuthURL, result.SessionID
		}
	case service.PlatformAnthropic:
		var result *service.GenerateAuthURLResult
		result, err = h.claudeOAuth.GenerateAuthURL(ctx, nil)
		if err == nil {
			authURL, grant.SessionID = result.AuthURL, result.SessionID
		}
	case service.PlatformGemini:
		var result *service.GeminiAuthURLResult
		result, err = h.geminiOAuth.GenerateAuthURL(ctx, nil, req.RedirectURI, "", req.OAuthType, "")
		if err == nil {
			authURL, grant.SessionID = result.AuthURL, result.SessionID
		}
	case service.PlatformAntigravity:
		var result *service.AntigravityAuthURLResult
		result, err = h.antigravityOAuth.GenerateAuthURL(ctx, nil)
		if err == nil {
			authURL, grant.SessionID = result.AuthURL, result.SessionID
		}
	case service.PlatformGrok:
		var result *service.GrokAuthURLResult
		result, err = h.grokOAuth.GenerateAuthURL(ctx, nil, req.RedirectURI)
		if err == nil {
			authURL, grant.SessionID = result.AuthURL, result.SessionID
		}
	default:
		response.BadRequest(c, "OAuth is not supported for this platform")
		return
	}
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	u, err := url.Parse(authURL)
	if err != nil {
		response.ErrorFrom(c, service.ErrResourceVerification)
		return
	}
	grant.State = u.Query().Get("state")
	payload, err := json.Marshal(grant)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	id, err := h.resources.SaveOAuthSession(ctx, userID, req.Platform, string(payload))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, gin.H{"session_id": id, "auth_url": authURL})
}

func (h *ResourceHandler) CompleteOAuth(c *gin.Context) {
	userID, _, ok := resourceSubject(c, false)
	if !ok {
		return
	}
	var req struct {
		SessionID string `json:"session_id" binding:"required,max=64"`
		Code      string `json:"code" binding:"required,max=16384"`
		State     string `json:"state" binding:"max=2000"`
	}
	if c.ShouldBindJSON(&req) != nil {
		response.BadRequest(c, "Invalid OAuth callback")
		return
	}
	ctx := c.Request.Context()
	platform, payload, err := h.resources.ClaimOAuthSession(ctx, userID, req.SessionID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	var grant resourceOAuthGrant
	if json.Unmarshal([]byte(payload), &grant) != nil || grant.Platform != platform {
		response.ErrorFrom(c, service.ErrResourceVerification)
		return
	}
	code, state := strings.TrimSpace(req.Code), strings.TrimSpace(req.State)
	if callback, parseErr := url.Parse(code); parseErr == nil && callback.Scheme != "" {
		code, state = callback.Query().Get("code"), callback.Query().Get("state")
	}
	if platform == service.PlatformAnthropic && strings.Contains(code, "#") {
		parts := strings.SplitN(code, "#", 2)
		code = parts[0]
		if state == "" {
			state = parts[1]
		}
	}
	if state != "" && state != grant.State {
		response.BadRequest(c, "Invalid OAuth state; start authorization again")
		return
	}
	if code == "" {
		response.BadRequest(c, "Authorization code is required")
		return
	}
	var credentials map[string]any
	switch platform {
	case service.PlatformOpenAI:
		var info *service.OpenAITokenInfo
		info, err = h.openaiOAuth.ExchangeCode(ctx, &service.OpenAIExchangeCodeInput{SessionID: grant.SessionID, Code: code, State: grant.State, RedirectURI: grant.RedirectURI})
		if err == nil {
			credentials = h.openaiOAuth.BuildAccountCredentials(info)
		}
	case service.PlatformAnthropic:
		var info *service.TokenInfo
		info, err = h.claudeOAuth.ExchangeCode(ctx, &service.ExchangeCodeInput{SessionID: grant.SessionID, Code: code})
		if err == nil {
			credentials = service.BuildClaudeAccountCredentials(info)
		}
	case service.PlatformGemini:
		var info *service.GeminiTokenInfo
		info, err = h.geminiOAuth.ExchangeCode(ctx, &service.GeminiExchangeCodeInput{SessionID: grant.SessionID, Code: code, State: grant.State, OAuthType: grant.OAuthType})
		if err == nil {
			credentials = h.geminiOAuth.BuildAccountCredentials(info)
		}
	case service.PlatformAntigravity:
		var info *service.AntigravityTokenInfo
		info, err = h.antigravityOAuth.ExchangeCode(ctx, &service.AntigravityExchangeCodeInput{SessionID: grant.SessionID, Code: code, State: grant.State})
		if err == nil {
			credentials = h.antigravityOAuth.BuildAccountCredentials(info)
		}
	case service.PlatformGrok:
		var info *service.GrokTokenInfo
		info, err = h.grokOAuth.ExchangeCode(ctx, &service.GrokExchangeCodeInput{SessionID: grant.SessionID, Code: code, State: grant.State, RedirectURI: grant.RedirectURI})
		if err == nil {
			credentials = h.grokOAuth.BuildAccountCredentials(info)
		}
	default:
		response.ErrorFrom(c, service.ErrResourceVerification)
		return
	}
	if err != nil {
		response.ErrorFrom(c, service.ErrResourceVerification)
		return
	}
	a, err := h.resources.CreateOAuth(ctx, userID, grant.Name, platform, grant.TestModel, credentials, grant.AllowedModels, grant.GroupID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, resourceDTO(a))
}
