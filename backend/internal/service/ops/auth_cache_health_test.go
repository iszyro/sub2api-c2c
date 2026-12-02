package ops

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type authHealthFixture struct{}

func (authHealthFixture) Health(context.Context) AuthCacheInvalidationHealth {
	return AuthCacheInvalidationHealth{Running: true, Processed: 12, Pending: 3}
}
func (authHealthFixture) AuthCacheInvalidationSubscriberHealth() AuthCacheInvalidationSubscriberHealth {
	return AuthCacheInvalidationSubscriberHealth{Connected: true, Failures: 2}
}
func (authHealthFixture) AuthLookupMetrics() APIKeyAuthLookupMetrics {
	return APIKeyAuthLookupMetrics{Total: 18, Rejected: 4, InFlight: 1, Capacity: 8}
}
func (authHealthFixture) InvalidAuthAbuseHealth() InvalidAuthAbuseHealth {
	return InvalidAuthAbuseHealth{Enabled: true, Tracked: 5, Blocks: 9}
}
func TestOpsAuthCacheHealthCapabilitiesPreserveSnapshotsAndNilSources(t *testing.T) {
	ctx := context.Background()
	fixture := authHealthFixture{}
	service := &OpsService{}
	service.SetAuthCacheHealthSources(fixture, fixture)
	require.Equal(t, OpsAuthCacheInvalidationHealth{
		Outbox: fixture.Health(ctx), Subscriber: fixture.AuthCacheInvalidationSubscriberHealth(),
		Lookup: fixture.AuthLookupMetrics(), InvalidAbuse: fixture.InvalidAuthAbuseHealth(),
	}, service.GetAuthCacheInvalidationHealth(ctx))
	service.SetAuthCacheHealthSources(nil, nil)
	require.Equal(t, OpsAuthCacheInvalidationHealth{}, service.GetAuthCacheInvalidationHealth(ctx))
	var absent *OpsService
	require.NotPanics(t, func() { absent.SetAuthCacheHealthSources(fixture, fixture) })
	require.Equal(t, OpsAuthCacheInvalidationHealth{}, absent.GetAuthCacheInvalidationHealth(ctx))
}
