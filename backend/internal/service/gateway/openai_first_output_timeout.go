package gateway

import (
	bufio "bufio"
	bytes "bytes"
	context "context"
	errors "errors"
	fmt "fmt"
	logger "github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	gin "github.com/gin-gonic/gin"
	io "io"
	http "net/http"
	os "os"
	runtime "runtime"
	strings "strings"
	sync "sync"
	atomic "sync/atomic"
	time "time"
)

const (
	openAIFirstOutputStageMemoryLimit        = 64 * 1024
	OpenAIFirstOutputStageMaxBytes           = 8 * 1024 * 1024
	OpenAIFirstOutputScannerFramingAllowance = 64
	openAIFirstOutputGuardQueueSize          = 1
	openAIDefaultStreamQueueSize             = 16
)

var (
	ErrOpenAIFirstOutputStageLimit   = errors.New("openai first-output staging limit exceeded")
	ErrOpenAIFirstOutputScannerLimit = errors.New("openai pre-output scanner token limit exceeded")
)

type OpenAIFirstOutputStage struct {
	InternalLimit int64 `json:"-" yaml:"-" xml:"-"`
	size          int64
	memory        bytes.Buffer
	TempFile      *os.File                 `json:"-" yaml:"-" xml:"-"`
	TempPath      string                   `json:"-" yaml:"-" xml:"-"`
	CreateTemp    func() (*os.File, error) `json:"-" yaml:"-" xml:"-"`
	RemoveFile    func(string) error       `json:"-" yaml:"-" xml:"-"`
	MemoryOnly    bool                     `json:"-" yaml:"-" xml:"-"`
	cleanupErr    error
	Closed        bool `json:"-" yaml:"-" xml:"-"`
}

func NewOpenAIFirstOutputStage(limit int64) *OpenAIFirstOutputStage {
	if limit < 1 {
		limit = 1
	}
	return &OpenAIFirstOutputStage{
		InternalLimit: limit,
		CreateTemp:    func() (*os.File, error) { return os.CreateTemp("", "sub2api-openai-first-output-*") },
		RemoveFile:    os.Remove,
		MemoryOnly:    runtime.GOOS == "windows",
	}
}

func NewDefaultOpenAIFirstOutputStage() *OpenAIFirstOutputStage {
	return NewOpenAIFirstOutputStage(OpenAIFirstOutputStageMaxBytes)
}

func OpenAIFirstOutputEventQueueSize(guardFirstOutput bool) int {
	if guardFirstOutput {
		return openAIFirstOutputGuardQueueSize
	}
	return openAIDefaultStreamQueueSize
}

func OpenAIFirstOutputDynamicScanLines(guardActive *atomic.Bool) bufio.SplitFunc {
	return func(data []byte, atEOF bool) (advance int, token []byte, err error) {
		advance, token, err = bufio.ScanLines(data, atEOF)
		if err != nil || guardActive == nil || !guardActive.Load() {
			return advance, token, err
		}
		limit := OpenAIFirstOutputStageMaxBytes + OpenAIFirstOutputScannerFramingAllowance
		if token != nil {
			if len(token) > limit {
				return 0, nil, ErrOpenAIFirstOutputScannerLimit
			}
			return advance, token, nil
		}
		// At the limit with no delimiter, another byte would necessarily exceed
		// the guarded token budget. Fail before Scanner grows toward MaxLineSize.
		if len(data) >= limit {
			return 0, nil, ErrOpenAIFirstOutputScannerLimit
		}
		return advance, token, nil
	}
}

func (s *OpenAIFirstOutputStage) Buffered() int64 {
	if s == nil {
		return 0
	}
	return s.size
}

func (s *OpenAIFirstOutputStage) WriteString(value string) (int, error) {
	if err := s.prepareWrite(len(value)); err != nil {
		return 0, err
	}
	var n int
	var err error
	if s.TempFile == nil {
		n, err = s.memory.WriteString(value)
	} else {
		n, err = io.WriteString(s.TempFile, value)
	}
	s.size += int64(n)
	if err != nil {
		return n, fmt.Errorf("write first-output stage: %w", err)
	}
	return n, nil
}

func (s *OpenAIFirstOutputStage) Write(p []byte) (int, error) {
	if err := s.prepareWrite(len(p)); err != nil {
		return 0, err
	}
	var n int
	var err error
	if s.TempFile == nil {
		n, err = s.memory.Write(p)
	} else {
		n, err = s.TempFile.Write(p)
	}
	s.size += int64(n)
	if err != nil {
		return n, fmt.Errorf("write first-output stage: %w", err)
	}
	return n, nil
}

func (s *OpenAIFirstOutputStage) prepareWrite(incoming int) error {
	if s == nil || s.Closed {
		return os.ErrClosed
	}
	if int64(incoming) > s.InternalLimit-s.size {
		return fmt.Errorf("%w: buffered=%d incoming=%d limit=%d", ErrOpenAIFirstOutputStageLimit, s.size, incoming, s.InternalLimit)
	}
	if s.TempFile != nil || s.MemoryOnly || s.size+int64(incoming) <= openAIFirstOutputStageMemoryLimit {
		return nil
	}
	file, err := s.CreateTemp()
	if err != nil {
		return fmt.Errorf("create first-output spool: %w", err)
	}
	path := file.Name()
	// Unlink before writing any request data. Unix keeps the file descriptor
	// readable, while crashes and SIGKILL cannot leave a named plaintext spool.
	if unlinkErr := s.RemoveFile(path); unlinkErr != nil {
		closeErr := file.Close()
		removeErr := s.RemoveFile(path)
		if errors.Is(removeErr, os.ErrNotExist) {
			removeErr = nil
		}
		s.MemoryOnly = true
		if removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			s.TempPath = path
		}
		s.cleanupErr = errors.Join(
			s.cleanupErr,
			fmt.Errorf("unlink first-output spool before use: %w", unlinkErr),
			closeErr,
			removeErr,
		)
		return nil
	}
	if _, err := file.Write(s.memory.Bytes()); err != nil {
		_ = file.Close()
		return fmt.Errorf("initialize first-output spool: %w", err)
	}
	s.TempFile = file
	s.TempPath = path
	s.memory.Reset()
	return nil
}

func (s *OpenAIFirstOutputStage) CommitTo(dst io.Writer) error {
	if s == nil || s.Closed {
		return os.ErrClosed
	}
	if s.TempFile == nil {
		if _, err := io.Copy(dst, bytes.NewReader(s.memory.Bytes())); err != nil {
			return err
		}
	} else {
		if _, err := s.TempFile.Seek(0, io.SeekStart); err != nil {
			return fmt.Errorf("seek first-output spool: %w", err)
		}
		if _, err := io.CopyN(dst, s.TempFile, s.size); err != nil {
			return err
		}
	}
	if err := s.Close(); err != nil {
		// Delivery succeeded. Preserve cleanup failures for the handler's deferred
		// cleanup/logging pass instead of turning committed bytes into a stream error.
		s.cleanupErr = errors.Join(s.cleanupErr, err)
	}
	return nil
}

func (s *OpenAIFirstOutputStage) Close() error {
	if s == nil {
		return nil
	}
	if s.Closed && s.TempFile == nil && s.TempPath == "" && s.cleanupErr == nil {
		return nil
	}
	s.Closed = true
	s.size = 0
	s.memory.Reset()
	closeErr := s.cleanupErr
	s.cleanupErr = nil
	if s.TempFile != nil {
		closeErr = errors.Join(closeErr, s.TempFile.Close())
		s.TempFile = nil
	}
	if s.TempPath != "" {
		removeErr := s.RemoveFile(s.TempPath)
		if removeErr == nil || errors.Is(removeErr, os.ErrNotExist) {
			s.TempPath = ""
		} else {
			closeErr = errors.Join(closeErr, removeErr)
		}
	}
	return closeErr
}

func (s *OpenAIGatewayService) OpenAIFirstOutputTimeout(reasoningEffort string) time.Duration {
	if s == nil || s.Cfg == nil || s.Cfg.Gateway.OpenAIFirstOutputTimeoutSeconds <= 0 {
		return 0
	}
	seconds := s.Cfg.Gateway.OpenAIFirstOutputTimeoutSeconds
	switch strings.ToLower(strings.TrimSpace(reasoningEffort)) {
	case "high", "xhigh", "max":
		if override := s.Cfg.Gateway.OpenAIHighEffortFirstOutputTimeoutSeconds; override > 0 {
			seconds = override
		}
	}
	return time.Duration(seconds) * time.Second
}

// newOpenAIFirstOutputTimeoutError records the timeout as an upstream attempt
// and returns the failover error. proxyID/proxyName are supplied by the caller
// because the same deadline is enforced over HTTP and WebSocket transports,
// whose direct-route semantics differ (see opsUpstreamWSProxyAttribution).
func (s *OpenAIGatewayService) NewOpenAIFirstOutputTimeoutError(
	ctx context.Context,
	c *gin.Context,
	account *svc_contracts.Account,
	proxyID *int64,
	proxyName string,
	startTime time.Time,
	originalModel string,
	reasoningEffort string,
	timeout time.Duration,
	phase string,
	responseHeaders http.Header,
) *UpstreamFailoverError {
	elapsed := time.Since(startTime)
	logger.LegacyPrintf(
		"service.openai_gateway",
		"OpenAI first output timeout: account=%d model=%s effort=%s phase=%s elapsed=%s limit=%s",
		account.ID, originalModel, reasoningEffort, phase, elapsed, timeout,
	)
	requestID := strings.TrimSpace(responseHeaders.Get("x-request-id"))
	AppendOpsUpstreamError(c, svc_contracts.OpsUpstreamErrorEvent{
		ProxyID:   proxyID,
		ProxyName: proxyName,
		Platform:  account.Platform, AccountID: account.ID, AccountName: account.Name,
		UpstreamStatusCode: http.StatusGatewayTimeout, UpstreamRequestID: requestID,
		Kind: "first_output_timeout", Message: "OpenAI upstream produced no semantic output before the deadline",
		Detail: fmt.Sprintf("phase=%s elapsed_ms=%d timeout_ms=%d", phase, elapsed.Milliseconds(), timeout.Milliseconds()),
	})
	if s.InternalRateLimitService != nil {
		s.InternalRateLimitService.HandleStreamTimeout(ctx, account, originalModel)
	}
	return &UpstreamFailoverError{
		StatusCode:      http.StatusGatewayTimeout,
		ResponseBody:    []byte(`{"error":{"type":"first_output_timeout","message":"Upstream produced no output before the deadline"}}`),
		ResponseHeaders: responseHeaders.Clone(), SafeToFailoverAfterWrite: true,
	}
}

type OpenAIFirstOutputHeaderGuard struct {
	cancel  context.CancelFunc
	release context.CancelFunc
	timer   *time.Timer
	fired   chan struct{}
	once    sync.Once
}

func newOpenAIFirstOutputHeaderGuard(
	ctx context.Context,
	release context.CancelFunc,
	deadline time.Time,
) (context.Context, *OpenAIFirstOutputHeaderGuard) {
	guardedCtx, cancel := context.WithCancel(ctx)
	guard := &OpenAIFirstOutputHeaderGuard{cancel: cancel, release: release, fired: make(chan struct{})}
	remaining := time.Until(deadline)
	if remaining <= 0 {
		remaining = time.Nanosecond
	}
	guard.timer = time.AfterFunc(remaining, func() {
		close(guard.fired)
		cancel()
	})
	return guardedCtx, guard
}

func (g *OpenAIFirstOutputHeaderGuard) stopHeaderWait() bool {
	if g.timer.Stop() {
		return false
	}
	<-g.fired
	return true
}

func (g *OpenAIFirstOutputHeaderGuard) InternalClose() {
	g.once.Do(func() {
		g.timer.Stop()
		g.cancel()
		g.release()
	})
}

type OpenAIRequestContextReadCloser struct {
	io.ReadCloser
	cleanup func()
	once    sync.Once
	err     error
}

func (r *OpenAIRequestContextReadCloser) Close() error {
	r.once.Do(func() {
		r.cleanup()
		r.err = r.ReadCloser.Close()
	})
	return r.err
}
