package reporting_test

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_reporting "github.com/Wei-Shaw/sub2api/internal/service/reporting"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestParseUsageRequestType(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name    string
		input   string
		want    svc_contracts.RequestType
		wantErr bool
	}

	cases := []testCase{
		{name: "unknown", input: "unknown", want: svc_contracts.RequestTypeUnknown},
		{name: "sync", input: "sync", want: svc_contracts.RequestTypeSync},
		{name: "stream", input: "stream", want: svc_contracts.RequestTypeStream},
		{name: "ws_v2", input: "ws_v2", want: svc_contracts.RequestTypeWSV2},
		{name: "case_insensitive", input: "WS_V2", want: svc_contracts.RequestTypeWSV2},
		{name: "trim_spaces", input: "  stream  ", want: svc_contracts.RequestTypeStream},
		{name: "invalid", input: "xxx", wantErr: true},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := svc_reporting.ParseUsageRequestType(tc.input)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestRequestTypeNormalizeAndString(t *testing.T) {
	t.Parallel()

	require.Equal(t, svc_contracts.RequestTypeUnknown, svc_contracts.RequestType(99).Normalize())
	require.Equal(t, "unknown", svc_contracts.RequestType(99).String())
	require.Equal(t, "sync", svc_contracts.RequestTypeSync.String())
	require.Equal(t, "stream", svc_contracts.RequestTypeStream.String())
	require.Equal(t, "ws_v2", svc_contracts.RequestTypeWSV2.String())
}

func TestRequestTypeFromLegacy(t *testing.T) {
	t.Parallel()

	require.Equal(t, svc_contracts.RequestTypeWSV2, svc_contracts.RequestTypeFromLegacy(false, true))
	require.Equal(t, svc_contracts.RequestTypeStream, svc_contracts.RequestTypeFromLegacy(true, false))
	require.Equal(t, svc_contracts.RequestTypeSync, svc_contracts.RequestTypeFromLegacy(false, false))
}

func TestApplyLegacyRequestFields(t *testing.T) {
	t.Parallel()

	stream, ws := svc_contracts.ApplyLegacyRequestFields(svc_contracts.RequestTypeSync, true, true)
	require.False(t, stream)
	require.False(t, ws)

	stream, ws = svc_contracts.ApplyLegacyRequestFields(svc_contracts.RequestTypeStream, false, true)
	require.True(t, stream)
	require.False(t, ws)

	stream, ws = svc_contracts.ApplyLegacyRequestFields(svc_contracts.RequestTypeWSV2, false, false)
	require.True(t, stream)
	require.True(t, ws)

	stream, ws = svc_contracts.ApplyLegacyRequestFields(svc_contracts.RequestTypeUnknown, true, false)
	require.True(t, stream)
	require.False(t, ws)
}

func TestUsageLogSyncRequestTypeAndLegacyFields(t *testing.T) {
	t.Parallel()

	log := &svc_contracts.UsageLog{RequestType: svc_contracts.RequestTypeWSV2, Stream: false, OpenAIWSMode: false}
	log.SyncRequestTypeAndLegacyFields()

	require.Equal(t, svc_contracts.RequestTypeWSV2, log.RequestType)
	require.True(t, log.Stream)
	require.True(t, log.OpenAIWSMode)
}

func TestUsageLogEffectiveRequestTypeFallback(t *testing.T) {
	t.Parallel()

	log := &svc_contracts.UsageLog{RequestType: svc_contracts.RequestTypeUnknown, Stream: true, OpenAIWSMode: true}
	require.Equal(t, svc_contracts.RequestTypeWSV2, log.EffectiveRequestType())
}

func TestUsageLogEffectiveRequestTypeNilReceiver(t *testing.T) {
	t.Parallel()

	var log *svc_contracts.UsageLog
	require.Equal(t, svc_contracts.RequestTypeUnknown, log.EffectiveRequestType())
}

func TestUsageLogSyncRequestTypeAndLegacyFieldsNilReceiver(t *testing.T) {
	t.Parallel()

	var log *svc_contracts.UsageLog
	log.SyncRequestTypeAndLegacyFields()
}
