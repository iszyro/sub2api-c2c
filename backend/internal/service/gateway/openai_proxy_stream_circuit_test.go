package gateway_test

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func TestOpenAIProxyStreamCircuitThresholdTTLAndSuccessReset(t *testing.T) {
	base := time.Unix(1_800_000_000, 0)
	circuit := svc_gateway.NewOpenAIProxyStreamCircuit(svc_gateway.OpenAIProxyStreamCircuitSettings{
		InternalFailureThreshold: 2,
		FailureWindow:            time.Minute,
		QuarantineTTL:            10 * time.Minute,
		MaxEntries:               16,
	})

	tripped, _ := circuit.RecordFailure(1, base)
	require.False(t, tripped)
	require.False(t, circuit.IsBlocked(1, base))
	require.True(t, circuit.RecordSuccess(1))

	tripped, _ = circuit.RecordFailure(1, base.Add(10*time.Second))
	require.False(t, tripped, "success must clear the previous failure observation")
	tripped, until := circuit.RecordFailure(1, base.Add(20*time.Second))
	require.True(t, tripped)
	require.Equal(t, base.Add(20*time.Second+10*time.Minute), until)
	require.True(t, circuit.IsBlocked(1, until.Add(-time.Nanosecond)))
	require.False(t, circuit.IsBlocked(1, until), "TTL expiry must re-admit the proxy")

	tripped, _ = circuit.RecordFailure(2, base)
	require.False(t, tripped)
	tripped, _ = circuit.RecordFailure(2, base.Add(2*time.Minute))
	require.False(t, tripped, "failures outside the window must not accumulate")
}

func TestOpenAIProxyStreamCircuitCollapsesBurstFailures(t *testing.T) {
	base := time.Unix(1_800_000_000, 0)
	circuit := svc_gateway.NewOpenAIProxyStreamCircuit(svc_gateway.OpenAIProxyStreamCircuitSettings{
		InternalFailureThreshold: 2,
		FailureWindow:            time.Minute,
		QuarantineTTL:            10 * time.Minute,
		CollapseInterval:         3 * time.Second,
		MaxEntries:               16,
	})

	// One HTTP/2 connection loss kills several multiplexed streams at once:
	// the near-simultaneous reports must count as a single failure event.
	tripped, _ := circuit.RecordFailure(1, base)
	require.False(t, tripped)
	tripped, _ = circuit.RecordFailure(1, base.Add(time.Second))
	require.False(t, tripped, "burst failures inside the collapse interval must merge")
	tripped, _ = circuit.RecordFailure(1, base.Add(2*time.Second))
	require.False(t, tripped, "burst failures inside the collapse interval must merge")
	require.False(t, circuit.IsBlocked(1, base.Add(2*time.Second)))

	// A second, distinct incident past the collapse interval still trips.
	tripped, _ = circuit.RecordFailure(1, base.Add(5*time.Second))
	require.True(t, tripped)
	require.True(t, circuit.IsBlocked(1, base.Add(5*time.Second)))
}

func TestOpenAIProxyStreamCircuitDisabled(t *testing.T) {
	base := time.Unix(1_800_000_000, 0)
	circuit := svc_gateway.NewOpenAIProxyStreamCircuit(svc_gateway.OpenAIProxyStreamCircuitSettings{
		InternalDisabled:         true,
		InternalFailureThreshold: 1,
		FailureWindow:            time.Minute,
		QuarantineTTL:            10 * time.Minute,
		MaxEntries:               16,
	})

	tripped, _ := circuit.RecordFailure(1, base)
	require.False(t, tripped)
	require.False(t, circuit.IsBlocked(1, base))
	require.Equal(t, 0, circuit.ActiveBlockCount(base))
}

func TestOpenAIProxyStreamCircuitActiveBlockCount(t *testing.T) {
	base := time.Unix(1_800_000_000, 0)
	circuit := svc_gateway.NewOpenAIProxyStreamCircuit(svc_gateway.OpenAIProxyStreamCircuitSettings{
		InternalFailureThreshold: 1,
		FailureWindow:            time.Minute,
		QuarantineTTL:            10 * time.Minute,
		MaxEntries:               16,
	})

	require.Equal(t, 0, circuit.ActiveBlockCount(base))
	tripped, until := circuit.RecordFailure(1, base)
	require.True(t, tripped)
	circuit.RecordFailure(2, base) // second proxy also tripped (threshold 1)
	require.Equal(t, 2, circuit.ActiveBlockCount(base.Add(time.Second)))
	require.Equal(t, 0, circuit.ActiveBlockCount(until), "expired quarantines must not count")
}

func TestOpenAIProxyStreamQuarantineBypassContext(t *testing.T) {
	proxyID := int64(7)
	account := &svc_contracts.Account{ID: 1, Platform: svc_contracts.PlatformOpenAI, ProxyID: &proxyID}
	svc := &svc_gateway.OpenAIGatewayService{}
	svc.OpenaiProxyStreamCircuit = svc_gateway.NewOpenAIProxyStreamCircuit(svc_gateway.OpenAIProxyStreamCircuitSettings{
		InternalFailureThreshold: 1,
		FailureWindow:            time.Minute,
		QuarantineTTL:            10 * time.Minute,
		MaxEntries:               16,
	})
	svc.OpenaiProxyStreamCircuit.RecordFailure(proxyID, time.Now())

	ctx := context.Background()
	require.True(t, svc.IsOpenAIProxyStreamQuarantined(ctx, account))
	require.False(t, svc.IsOpenAIProxyStreamQuarantined(svc_gateway.WithOpenAIProxyStreamQuarantineBypass(ctx), account))
}

func TestOpenAIProxyStreamCircuitBoundsEntries(t *testing.T) {
	base := time.Unix(1_800_000_000, 0)
	circuit := svc_gateway.NewOpenAIProxyStreamCircuit(svc_gateway.OpenAIProxyStreamCircuitSettings{
		InternalFailureThreshold: 1,
		FailureWindow:            time.Minute,
		QuarantineTTL:            10 * time.Minute,
		MaxEntries:               2,
	})

	circuit.RecordFailure(1, base)
	circuit.RecordFailure(2, base.Add(time.Second))
	circuit.RecordFailure(3, base.Add(2*time.Second))

	circuit.Mu.Lock()
	defer circuit.Mu.Unlock()
	require.Len(t, circuit.Entries, 2)
	_, oldestRetained := circuit.Entries[1]
	require.False(t, oldestRetained, "the oldest entry must be evicted at the bound")
}
