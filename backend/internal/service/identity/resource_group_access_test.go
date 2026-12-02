package identity

import (
	c "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestOwnedGroupBindingPermission(t *testing.T) {
	owner, other := int64(7), int64(8)
	svc := &APIKeyService{}
	user := &c.User{ID: owner}
	require.True(t, svc.canUserBindGroupInternal(user, &c.Group{OwnerUserID: &owner, IsExclusive: true}, nil))
	require.False(t, svc.canUserBindGroupInternal(user, &c.Group{OwnerUserID: &other, IsExclusive: false}, nil))
	require.True(t, svc.canUserBindGroupInternal(user, &c.Group{ID: 1, IsExclusive: false}, nil))
}
