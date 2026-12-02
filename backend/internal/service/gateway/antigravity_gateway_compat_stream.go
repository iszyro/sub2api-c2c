package gateway

import (
	bufio "bufio"
	json "encoding/json"
	errors "errors"
	fmt "fmt"
	antigravity "github.com/Wei-Shaw/sub2api/internal/pkg/antigravity"
	apicompat "github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
	logger "github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	gin "github.com/gin-gonic/gin"
	io "io"
	http "net/http"
	strings "strings"
	time "time"
)

type AntigravityCompatStreamAdapter interface {
	Emit(*apicompat.AnthropicStreamEvent, *AntigravityClientWriter)
	Finalize(*AntigravityClientWriter)
	WriteError(*AntigravityClientWriter, string)
}

type AntigravityChatStreamAdapter struct {
	anthropicState *apicompat.AnthropicEventToResponsesState
	chatState      *apicompat.ResponsesEventToChatState
}

func NewAntigravityChatStreamAdapter(model string, includeUsage bool) *AntigravityChatStreamAdapter {
	anthropicState := apicompat.NewAnthropicEventToResponsesState()
	anthropicState.Model = model
	chatState := apicompat.NewResponsesEventToChatState()
	chatState.Model = model
	chatState.IncludeUsage = includeUsage
	return &AntigravityChatStreamAdapter{
		anthropicState: anthropicState,
		chatState:      chatState,
	}
}

func (a *AntigravityChatStreamAdapter) Emit(event *apicompat.AnthropicStreamEvent, writer *AntigravityClientWriter) {
	for _, responseEvent := range apicompat.AnthropicEventToResponsesEvents(event, a.anthropicState) {
		a.emitResponseEvent(&responseEvent, writer)
	}
}

func (a *AntigravityChatStreamAdapter) Finalize(writer *AntigravityClientWriter) {
	for _, responseEvent := range apicompat.FinalizeAnthropicResponsesStream(a.anthropicState) {
		a.emitResponseEvent(&responseEvent, writer)
	}
	for _, chunk := range apicompat.FinalizeResponsesChatStream(a.chatState) {
		if data, err := apicompat.ChatChunkToSSE(chunk); err == nil {
			writer.Write([]byte(data))
		}
	}
	writer.Write([]byte("data: [DONE]\n\n"))
}

func (a *AntigravityChatStreamAdapter) WriteError(writer *AntigravityClientWriter, reason string) {
	writer.Fprintf("data: {\"error\":{\"message\":%q,\"type\":\"upstream_error\"}}\n\n", reason)
}

func (a *AntigravityChatStreamAdapter) emitResponseEvent(event *apicompat.ResponsesStreamEvent, writer *AntigravityClientWriter) {
	for _, chunk := range apicompat.ResponsesEventToChatChunks(event, a.chatState) {
		if data, err := apicompat.ChatChunkToSSE(chunk); err == nil {
			writer.Write([]byte(data))
		}
	}
}

type AntigravityResponsesStreamAdapter struct {
	anthropicState *apicompat.AnthropicEventToResponsesState
}

func NewAntigravityResponsesStreamAdapter(model string) *AntigravityResponsesStreamAdapter {
	state := apicompat.NewAnthropicEventToResponsesState()
	state.Model = model
	return &AntigravityResponsesStreamAdapter{anthropicState: state}
}

func (a *AntigravityResponsesStreamAdapter) Emit(event *apicompat.AnthropicStreamEvent, writer *AntigravityClientWriter) {
	for _, responseEvent := range apicompat.AnthropicEventToResponsesEvents(event, a.anthropicState) {
		a.emitResponseEvent(responseEvent, writer)
	}
}

func (a *AntigravityResponsesStreamAdapter) Finalize(writer *AntigravityClientWriter) {
	for _, responseEvent := range apicompat.FinalizeAnthropicResponsesStream(a.anthropicState) {
		a.emitResponseEvent(responseEvent, writer)
	}
}

func (a *AntigravityResponsesStreamAdapter) WriteError(writer *AntigravityClientWriter, reason string) {
	writer.Fprintf("event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"upstream_error\",\"message\":%q}}\n\n", reason)
}

func (a *AntigravityResponsesStreamAdapter) emitResponseEvent(event apicompat.ResponsesStreamEvent, writer *AntigravityClientWriter) {
	if data, err := apicompat.ResponsesEventToSSE(event); err == nil {
		writer.Write([]byte(data))
	}
}

type AntigravityCompatScanEvent struct {
	line string
	err  error
}

type AntigravityCompatStreamSession struct {
	processor                   *antigravity.StreamingProcessor
	adapter                     AntigravityCompatStreamAdapter
	writer                      *AntigravityClientWriter
	usage                       *ClaudeUsage
	pendingEvents               []apicompat.AnthropicStreamEvent
	InternalFirstTokenMs        *int `json:"-" yaml:"-" xml:"-"`
	startTime                   time.Time
	meaningfulData              bool
	preContentKeepaliveSent     bool
	preContentKeepaliveInterval time.Duration
}

const (
	AntigravityCompatPreContentKeepaliveInterval = 15 * time.Second
	// Allow slow first tokens, but do not let comment-only streams reset the idle timer forever.
	antigravityCompatPreContentMaxWait = 2 * time.Minute
)

func NewAntigravityCompatStreamSession(
	model string,
	startTime time.Time,
	adapter AntigravityCompatStreamAdapter,
	writer *AntigravityClientWriter,
) *AntigravityCompatStreamSession {
	return &AntigravityCompatStreamSession{
		processor:                   antigravity.NewStreamingProcessor(model),
		adapter:                     adapter,
		writer:                      writer,
		usage:                       &ClaudeUsage{},
		startTime:                   startTime,
		preContentKeepaliveInterval: AntigravityCompatPreContentKeepaliveInterval,
	}
}

func (s *AntigravityCompatStreamSession) consume(line string) {
	claudeEvents := s.processor.ProcessLine(strings.TrimRight(line, "\r\n"))
	if len(claudeEvents) == 0 {
		return
	}
	s.consumeClaudeEvents(claudeEvents)
}

func (s *AntigravityCompatStreamSession) HasMeaningfulData() bool {
	return s.meaningfulData || s.processor.HasContent()
}

func (s *AntigravityCompatStreamSession) WritePreContentKeepalive(now time.Time) {
	// Intentional tradeoff: this commits HTTP 200 after 15s, so later upstream
	// failures cannot fail over; report them as SSE errors to the client instead.
	if s.HasMeaningfulData() || s.writer.Disconnected() || now.Sub(s.startTime) < s.preContentKeepaliveInterval {
		return
	}
	if s.writer.Write([]byte(": ping\n\n")) {
		s.preContentKeepaliveSent = true
	}
}

func (s *AntigravityCompatStreamSession) finish() (*AntigravityStreamResult, error) {
	finalEvents, usage := s.processor.Finish()
	mergeAntigravityCompatUsage(s.usage, usage)
	s.consumeClaudeEvents(finalEvents)
	if !s.HasMeaningfulData() && !s.writer.Disconnected() {
		if s.preContentKeepaliveSent {
			s.adapter.WriteError(s.writer, "empty_stream")
			return s.result(false), errors.New("empty Antigravity compatibility stream after keepalive")
		}
		return nil, antigravityCompatEmptyStreamError()
	}
	s.adapter.Finalize(s.writer)
	return s.result(s.writer.Disconnected()), nil
}

func (s *AntigravityCompatStreamSession) collectResult(clientDisconnect bool) *AntigravityStreamResult {
	_, usage := s.processor.Finish()
	mergeAntigravityCompatUsage(s.usage, usage)
	return s.result(clientDisconnect)
}

func (s *AntigravityCompatStreamSession) result(clientDisconnect bool) *AntigravityStreamResult {
	return &AntigravityStreamResult{
		InternalUsage:            s.usage,
		InternalFirstTokenMs:     s.InternalFirstTokenMs,
		InternalClientDisconnect: clientDisconnect,
	}
}

func (s *AntigravityCompatStreamSession) consumeClaudeEvents(data []byte) {
	var eventType string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "event:"):
			eventType = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		case strings.HasPrefix(line, "data:"):
			s.ConsumeClaudeData(eventType, strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		}
	}
}

func (s *AntigravityCompatStreamSession) ConsumeClaudeData(eventType, payload string) {
	var event apicompat.AnthropicStreamEvent
	if json.Unmarshal([]byte(payload), &event) != nil {
		return
	}
	if event.Type == "" {
		event.Type = eventType
	}
	if event.Usage != nil {
		MergeAnthropicUsage(s.usage, *event.Usage)
	}
	if event.Message != nil {
		MergeAnthropicUsage(s.usage, event.Message.Usage)
	}
	s.emitOrBuffer(event)
}

func (s *AntigravityCompatStreamSession) emitOrBuffer(event apicompat.AnthropicStreamEvent) {
	if s.meaningfulData {
		s.adapter.Emit(&event, s.writer)
		return
	}

	s.pendingEvents = append(s.pendingEvents, event)
	if !isMeaningfulAntigravityCompatEvent(&event) {
		return
	}

	s.meaningfulData = true
	ms := int(time.Since(s.startTime).Milliseconds())
	s.InternalFirstTokenMs = &ms
	for i := range s.pendingEvents {
		s.adapter.Emit(&s.pendingEvents[i], s.writer)
	}
	s.pendingEvents = nil
}

func isMeaningfulAntigravityCompatEvent(event *apicompat.AnthropicStreamEvent) bool {
	if event == nil {
		return false
	}
	if event.ContentBlock != nil {
		block := event.ContentBlock
		return block.Type == "tool_use" ||
			block.Text != "" ||
			block.Thinking != "" ||
			block.Source != nil
	}
	if event.Delta != nil {
		delta := event.Delta
		return delta.Text != "" ||
			delta.PartialJSON != "" ||
			delta.Thinking != ""
	}
	return false
}

func mergeAntigravityCompatUsage(dst *ClaudeUsage, src *antigravity.ClaudeUsage) {
	if dst == nil || src == nil {
		return
	}
	dst.InputTokens = src.InputTokens
	dst.OutputTokens = src.OutputTokens
	dst.CacheCreationInputTokens = src.CacheCreationInputTokens
	dst.CacheReadInputTokens = src.CacheReadInputTokens
	dst.ImageOutputTokens = src.ImageOutputTokens
}

func (s *AntigravityGatewayService) HandleAntigravityCompatStream(
	c *gin.Context,
	resp *http.Response,
	startTime time.Time,
	originalModel string,
	adapter AntigravityCompatStreamAdapter,
	prefix string,
) (*AntigravityStreamResult, error) {
	return s.HandleAntigravityCompatStreamWithKeepaliveInterval(c, resp, startTime, originalModel, adapter, prefix, AntigravityCompatPreContentKeepaliveInterval, antigravityCompatPreContentMaxWait)
}

func (s *AntigravityGatewayService) HandleAntigravityCompatStreamWithKeepaliveInterval(
	c *gin.Context, resp *http.Response, startTime time.Time, originalModel string,
	adapter AntigravityCompatStreamAdapter, prefix string, interval, maxPreContentWait time.Duration,
) (*AntigravityStreamResult, error) {
	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		return nil, errors.New("streaming not supported")
	}

	writer := NewAntigravityClientWriter(c.Writer, flusher, prefix)
	writer.BeforeFirstWrite = func() {
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Header("X-Accel-Buffering", "no")
		c.Status(http.StatusOK)
	}
	session := NewAntigravityCompatStreamSession(originalModel, startTime, adapter, writer)
	session.preContentKeepaliveInterval = interval
	events, stopScanner, maxLineSize, queueBudget := s.startAntigravityCompatScanner(resp.Body)
	defer stopScanner()

	timeout := s.antigravityCompatStreamTimeout()
	timeoutTimer, timeoutCh := newAntigravityCompatTimer(timeout)
	if timeoutTimer != nil {
		defer timeoutTimer.Stop()
	}
	keepaliveTicker, keepaliveCh := s.newAntigravityCompatKeepaliveTicker()
	if keepaliveTicker != nil {
		defer keepaliveTicker.Stop()
	}
	preContentDelay := time.Until(startTime.Add(interval))
	if preContentDelay < 0 {
		preContentDelay = 0
	}
	preContentTimer := time.NewTimer(preContentDelay)
	defer preContentTimer.Stop()
	preContentDeadline := startTime.Add(maxPreContentWait)
	deadlineDelay := time.Until(preContentDeadline)
	if deadlineDelay < 0 {
		deadlineDelay = 0
	}
	deadlineTimer := time.NewTimer(deadlineDelay)
	defer deadlineTimer.Stop()
	preContentTimeout := func() (*AntigravityStreamResult, error) {
		if session.preContentKeepaliveSent {
			writeAntigravityCompatStreamError(c, adapter, writer, "stream_timeout")
			return session.collectResult(false), fmt.Errorf("pre-content stream timeout")
		}
		return nil, antigravityCompatEmptyStreamError()
	}

	for {
		select {
		case event, open := <-events:
			if open {
				queueBudget.InternalRelease(len(event.line))
			}
			if !session.HasMeaningfulData() && !writer.Disconnected() && !time.Now().Before(preContentDeadline) {
				return preContentTimeout()
			}
			if !open {
				if !session.HasMeaningfulData() && !writer.Disconnected() {
					return HandleAntigravityCompatEmptyStream(c, session)
				}
				return session.finish()
			}
			if event.err != nil {
				return s.handleAntigravityCompatReadError(c, session, event.err, maxLineSize, prefix)
			}
			resetAntigravityCompatTimer(timeoutTimer, timeout)
			s.ObserveAntigravityGeminiSSELine(c, event.line)
			session.consume(event.line)

		case <-timeoutCh:
			if writer.Disconnected() {
				return session.collectResult(true), nil
			}
			if !session.HasMeaningfulData() {
				return preContentTimeout()
			}
			logger.LegacyPrintf("service.antigravity_gateway", "Stream data interval timeout (%s)", prefix)
			writeAntigravityCompatStreamError(c, adapter, writer, "stream_timeout")
			return session.collectResult(false), fmt.Errorf("stream data interval timeout")

		case <-keepaliveCh:
			if session.HasMeaningfulData() && !writer.Disconnected() {
				writer.Write([]byte(": ping\n\n"))
			}
		case now := <-preContentTimer.C:
			if !session.HasMeaningfulData() && !writer.Disconnected() && !now.Before(preContentDeadline) {
				return preContentTimeout()
			}
			session.WritePreContentKeepalive(now)
			if !session.HasMeaningfulData() && !writer.Disconnected() {
				preContentTimer.Reset(interval)
			}
		case <-deadlineTimer.C:
			if !session.HasMeaningfulData() && !writer.Disconnected() {
				return preContentTimeout()
			}
		}
	}
}

func HandleAntigravityCompatEmptyStream(c *gin.Context, session *AntigravityCompatStreamSession) (*AntigravityStreamResult, error) {
	if session.preContentKeepaliveSent {
		writeAntigravityCompatStreamError(c, session.adapter, session.writer, "empty_stream")
		return session.collectResult(false), errors.New("empty Antigravity compatibility stream after keepalive")
	}
	return nil, antigravityCompatEmptyStreamError()
}

func (s *AntigravityGatewayService) startAntigravityCompatScanner(
	body io.Reader,
) (<-chan AntigravityCompatScanEvent, func(), int, *SseQueueBudget) {
	maxLineSize := svc_contracts.DefaultMaxLineSize
	if s.InternalSettingService != nil && s.InternalSettingService.Cfg != nil && s.InternalSettingService.Cfg.Gateway.MaxLineSize > 0 {
		maxLineSize = s.InternalSettingService.Cfg.Gateway.MaxLineSize
	}
	scanner := bufio.NewScanner(body)
	scanBuf := GetSSEScannerBuf64K()
	scanner.Buffer(scanBuf[:0], maxLineSize)
	scanner.Split(NewBoundedSSESplit(s.antigravitySSEConfig(), maxLineSize, nil))

	queueBudget := NewSSEQueueBudget(s.antigravitySSEConfig())
	events := make(chan AntigravityCompatScanEvent, 16)
	done := make(chan struct{})
	go func() {
		defer PutSSEScannerBuf64K(scanBuf)
		defer close(events)
		send := func(event AntigravityCompatScanEvent) bool {
			if !queueBudget.InternalAcquire(len(event.line), done) {
				return false
			}
			select {
			case events <- event:
				return true
			case <-done:
				queueBudget.InternalRelease(len(event.line))
				return false
			}
		}
		for scanner.Scan() {
			if !send(AntigravityCompatScanEvent{line: scanner.Text()}) {
				return
			}
		}
		if err := scanner.Err(); err != nil {
			send(AntigravityCompatScanEvent{err: err})
		}
	}()
	return events, func() { close(done) }, maxLineSize, queueBudget
}

func (s *AntigravityGatewayService) antigravityCompatStreamTimeout() time.Duration {
	if s.InternalSettingService == nil || s.InternalSettingService.Cfg == nil {
		return 0
	}
	return time.Duration(s.InternalSettingService.Cfg.Gateway.StreamDataIntervalTimeout) * time.Second
}

func (s *AntigravityGatewayService) newAntigravityCompatKeepaliveTicker() (*time.Ticker, <-chan time.Time) {
	if s.InternalSettingService == nil || s.InternalSettingService.Cfg == nil {
		return nil, nil
	}
	interval := time.Duration(s.InternalSettingService.Cfg.Gateway.StreamKeepaliveInterval) * time.Second
	if interval <= 0 {
		return nil, nil
	}
	ticker := time.NewTicker(interval)
	return ticker, ticker.C
}

func newAntigravityCompatTimer(timeout time.Duration) (*time.Timer, <-chan time.Time) {
	if timeout <= 0 {
		return nil, nil
	}
	timer := time.NewTimer(timeout)
	return timer, timer.C
}

func resetAntigravityCompatTimer(timer *time.Timer, timeout time.Duration) {
	if timer == nil {
		return
	}
	if !timer.Stop() {
		select {
		case <-timer.C:
		default:
		}
	}
	timer.Reset(timeout)
}

func (s *AntigravityGatewayService) handleAntigravityCompatReadError(
	c *gin.Context,
	session *AntigravityCompatStreamSession,
	err error,
	maxLineSize int,
	prefix string,
) (*AntigravityStreamResult, error) {
	if !session.HasMeaningfulData() && !session.writer.Disconnected() {
		if session.preContentKeepaliveSent {
			writeAntigravityCompatStreamError(c, session.adapter, session.writer, "stream_read_error")
			return session.collectResult(false), fmt.Errorf("stream read error: %w", err)
		}
		return nil, antigravityCompatEmptyStreamError()
	}
	if disconnect, handled := handleStreamReadError(err, session.writer.Disconnected(), prefix); handled {
		return session.collectResult(disconnect), nil
	}
	if errors.Is(err, bufio.ErrTooLong) {
		logger.LegacyPrintf("service.antigravity_gateway", "SSE line too long (%s): max_size=%d error=%v", prefix, maxLineSize, err)
		writeAntigravityCompatStreamError(c, session.adapter, session.writer, "response_too_large")
		return session.result(false), err
	}
	writeAntigravityCompatStreamError(c, session.adapter, session.writer, "stream_read_error")
	return nil, fmt.Errorf("stream read error: %w", err)
}

func writeAntigravityCompatStreamError(
	c *gin.Context,
	adapter AntigravityCompatStreamAdapter,
	writer *AntigravityClientWriter,
	reason string,
) {
	adapter.WriteError(writer, reason)
	MarkResponseCommitted(c)
}

func antigravityCompatEmptyStreamError() error {
	logger.LegacyPrintf("service.antigravity_gateway", "Empty Antigravity compatibility stream, triggering failover")
	return &UpstreamFailoverError{
		StatusCode:             http.StatusBadGateway,
		ResponseBody:           []byte(`{"error":"empty stream response from upstream"}`),
		RetryableOnSameAccount: true,
	}
}

func (s *AntigravityGatewayService) HandleChatCompletionsStreamingFromAntigravity(
	c *gin.Context,
	resp *http.Response,
	startTime time.Time,
	originalModel string,
	includeUsage bool,
) (*AntigravityStreamResult, error) {
	return s.HandleAntigravityCompatStream(
		c,
		resp,
		startTime,
		originalModel,
		NewAntigravityChatStreamAdapter(originalModel, includeUsage),
		"antigravity chat completions stream",
	)
}

func (s *AntigravityGatewayService) HandleResponsesStreamingFromAntigravity(
	c *gin.Context,
	resp *http.Response,
	startTime time.Time,
	originalModel string,
) (*AntigravityStreamResult, error) {
	return s.HandleAntigravityCompatStream(
		c,
		resp,
		startTime,
		originalModel,
		NewAntigravityResponsesStreamAdapter(originalModel),
		"antigravity responses stream",
	)
}
