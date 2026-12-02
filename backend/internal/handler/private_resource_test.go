package handler

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestPrivateResourceDTOExcludesCredentialsAndInternalState(t *testing.T) {
	owner := int64(7)
	a := &service.Account{ID: 42, OwnerUserID: &owner, Name: "resource", Platform: "openai", Status: "active",
		Credentials: map[string]any{"api_key": "secret", "private_api_key_ciphertext": "cipher"},
		Extra:       map[string]any{"internal": "private"}, ErrorMessage: "upstream secret"}
	body, err := json.Marshal(resourceDTO(a))
	require.NoError(t, err)
	require.NotContains(t, string(body), "secret")
	require.NotContains(t, string(body), "cipher")
	require.NotContains(t, string(body), "internal")
	require.NotContains(t, string(body), `"rate_multiplier"`)
}

func TestPrivateResourceRejectsCustomConsumptionRate(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 7})
	c.Request = httptest.NewRequest("POST", "/api/v1/user/resources", strings.NewReader(`{"name":"resource","api_key":"sk-private-test","rate_multiplier":0.5}`))
	c.Request.Header.Set("Content-Type", "application/json")
	h := &ResourceHandler{} // Must reject before invoking resource verification/storage.
	h.Create(c)
	require.Equal(t, 400, c.Writer.Status())
}

func TestUserGroupBillingInfoUsesPersistedGroupRate(t *testing.T) {
	id := int64(42)
	info := buildKeyBillingInfo(&service.APIKey{GroupID: &id, Group: &service.Group{ID: id, RateMultiplier: 0}}, 0, time.Now())
	require.Equal(t, 0.0, info.GroupRateMultiplier)
	require.Equal(t, 0.0, info.ResolvedRateMultiplier)
	require.Equal(t, 0.0, info.EffectiveRateMultiplier)
	require.False(t, info.PeakRateEnabled)
}
