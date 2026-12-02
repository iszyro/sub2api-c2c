package middleware

import (
	"context"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestPrivateResourceEndpointsFailClosed(t *testing.T) {
	for _, tc := range []struct {
		method, path, upgrade string
		allowed               bool
	}{
		{"POST", "/v1/chat/completions", "", true},
		{"POST", "/v1/responses", "", true},
		{"POST", "/v1/responses/compact", "", true},
		{"POST", "/responses", "", true},
		{"GET", "/v1/models", "", true},
		{"POST", "/v1/images/generations", "", false},
		{"POST", "/v1/messages", "", true},
		{"GET", "/v1/responses", "websocket", false},
		{"POST", "/antigravity/v1/responses", "", false},
		{"POST", "/v1/batches", "", false},
		{"GET", "/v1beta/models", "", true},
		{"POST", "/v1beta/models/gemini:generateContent", "", true},
		{"POST", "/v1beta/models/gemini:streamGenerateContent", "", true},
	} {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(tc.method, tc.path, nil)
			c.Request.Header.Set("Upgrade", tc.upgrade)
			require.Equal(t, tc.allowed, privateResourceEndpointAllowed(c))
		})
	}
}

func TestUserOwnedGroupUsesNormalGroupAssignment(t *testing.T) {
	id, owner := int64(42), int64(7)
	a := &service.Account{ID: id, OwnerUserID: &owner, Platform: service.PlatformDeepseek, Status: "active", Schedulable: true}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/v1/chat/completions", nil)
	c.Request = c.Request.WithContext(service.WithResourceScope(context.Background(), service.ResourceScope{UserID: owner, GroupID: id, Platform: a.Platform, Accounts: []service.Account{*a}}))
	c.Set(string(ContextKeyAPIKey), &service.APIKey{UserID: owner, GroupID: &id})
	// No setting service: the private scope must pass without querying the
	// public pool's allow-ungrouped-keys switch.
	RequireGroupAssignment(nil, AnthropicErrorWriter)(c)
	require.False(t, c.IsAborted())
}

func TestUserOwnedGroupAuthorizationAndFreeBalancePolicy(t *testing.T) {
	owner, other, gid := int64(7), int64(8), int64(11)
	key := &service.APIKey{UserID: owner, GroupID: &gid, User: &service.User{ID: owner}, Group: &service.Group{ID: gid, OwnerUserID: &owner, IsExclusive: true, RateMultiplier: 0}}
	require.True(t, validateAPIKeyGroupAllowed(key))
	require.True(t, isFreeUserOwnedGroup(key))
	key.Group.OwnerUserID = &other
	require.False(t, validateAPIKeyGroupAllowed(key))
	require.False(t, isFreeUserOwnedGroup(key))
	key.Group.OwnerUserID = &owner
	key.Group.RateMultiplier = 1
	require.False(t, isFreeUserOwnedGroup(key))
}
