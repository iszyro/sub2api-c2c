package gateway

import (
	openaiwsv2 "github.com/Wei-Shaw/sub2api/internal/service/openai_ws_v2"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// openAIWSIdlePingCapable is intentionally separate from openAIWSClientConn.
// A pool probe happens while no goroutine is reading an idle connection, which
// is not safe for every WebSocket implementation.
type OpenAIWSIdlePingCapable interface {
	SupportsIdlePingWithoutReader() bool
}

// openAIWSReaderLoopCapable 声明该实现的控制帧只在阻塞读期间被消费，
// 连接池需为其常驻一个读循环，否则空闲连接无法应答上游 ping。
type OpenAIWSReaderLoopCapable interface {
	RequiresReaderLoop() bool
}

// openAIWSUpstreamPingCounter 报告连接收到过多少个上游 ping 帧，用于核对读循环是否在应答保活。
type OpenAIWSUpstreamPingCounter interface {
	UpstreamPingCount() int64
}

// openAIWSForceCloser 不做关闭握手直接切断连接，用于对端已不响应的场景。
type OpenAIWSForceCloser interface {
	CloseNow() error
}

type OpenAIWSTransportMetricsDialer interface {
	SnapshotTransportMetrics() svc_contracts.OpenAIWSTransportMetricsSnapshot
}

var _ openaiwsv2.FrameConn = (*svc_contracts.CoderOpenAIWSClientConn)(nil)
