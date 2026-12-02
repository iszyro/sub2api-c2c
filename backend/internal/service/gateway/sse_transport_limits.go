package gateway

import (
	bufio "bufio"
	bytes "bytes"
	errors "errors"
	fmt "fmt"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	io "io"
	atomic "sync/atomic"
)

const (
	DefaultSSEQueueMaxBytes = 8 << 20
	DefaultSSEEventMaxLines = 4096
)

// sseQueueBudget bounds queued payload bytes, in addition to the channel's
// event count. A single line larger than the budget reserves the whole budget:
// legitimate image frames still pass, but cannot fill all 16 queue slots. The
// consumer's current line and the producer's next line/scanner buffer are not
// queue storage and remain subject to the line/event limits.
//
// There is one producer and one consumer. Release on dequeue, not on shutdown,
// so cancellation never depends on draining an abandoned queue.
type SseQueueBudget struct {
	InternalLimit int64        `json:"-" yaml:"-" xml:"-"`
	InternalUsed  atomic.Int64 `json:"-" yaml:"-" xml:"-"`
	available     chan struct{}
}

func NewSSEQueueBudget(cfg *config.Config) *SseQueueBudget {
	limit := int64(DefaultSSEQueueMaxBytes)
	if cfg != nil && cfg.Gateway.SSEQueueMaxBytes > 0 {
		limit = cfg.Gateway.SSEQueueMaxBytes
	}
	return &SseQueueBudget{InternalLimit: limit, available: make(chan struct{}, 1)}
}

func (b *SseQueueBudget) weight(size int) int64 {
	return min(int64(size), b.InternalLimit)
}

func (b *SseQueueBudget) InternalAcquire(size int, done <-chan struct{}) bool {
	weight := b.weight(size)
	for {
		select {
		case <-done:
			return false
		default:
		}
		used := b.InternalUsed.Load()
		if weight <= b.InternalLimit-used && b.InternalUsed.CompareAndSwap(used, used+weight) {
			return true
		}
		select {
		case <-done:
			return false
		case <-b.available:
		}
	}
}

func (b *SseQueueBudget) InternalRelease(size int) {
	if size == 0 {
		return
	}
	b.InternalUsed.Add(-b.weight(size))
	select {
	case b.available <- struct{}{}:
	default:
	}
}

var ErrSSETransportLimit = errors.New("upstream SSE transport limit exceeded")

type SseEventLimits struct {
	MaxBytes int64 `json:"-" yaml:"-" xml:"-"`
	MaxLines int   `json:"-" yaml:"-" xml:"-"`
	bytes    int64
	lines    int
}

func NewSSEEventLimits(cfg *config.Config, maxLineSize int) *SseEventLimits {
	if maxLineSize <= 0 {
		maxLineSize = svc_contracts.DefaultMaxLineSize
	}
	limits := &SseEventLimits{MaxBytes: int64(maxLineSize), MaxLines: DefaultSSEEventMaxLines}
	if cfg != nil {
		if cfg.Gateway.SSEEventMaxBytes > 0 {
			limits.MaxBytes = cfg.Gateway.SSEEventMaxBytes
		}
		if cfg.Gateway.SSEEventMaxLines > 0 {
			limits.MaxLines = cfg.Gateway.SSEEventMaxLines
		}
	}
	return limits
}

func (l *SseEventLimits) observe(line []byte, wireBytes int) error {
	if len(bytes.TrimRight(line, "\r\n")) == 0 {
		l.bytes, l.lines = 0, 0
		return nil
	}
	if int64(wireBytes) > l.MaxBytes-l.bytes || l.lines >= l.MaxLines {
		return l.exceeded()
	}
	l.bytes += int64(wireBytes)
	l.lines++
	return nil
}

func (l *SseEventLimits) exceeded() error {
	// Preserve the existing upstream response_too_large error paths. This is
	// an SSE framing limit, independent of JSON/protocol translation.
	return fmt.Errorf("%w: %w: SSE event exceeds %d bytes or %d lines", ErrSSETransportLimit, bufio.ErrTooLong, l.MaxBytes, l.MaxLines)
}

// newBoundedSSESplit limits complete events as well as incomplete lines. Without
// this, an upstream can bypass a single-line cap by never sending a blank line.
// next may preserve line endings or enforce the OpenAI pre-output guard.
func NewBoundedSSESplit(cfg *config.Config, maxLineSize int, next bufio.SplitFunc) bufio.SplitFunc {
	if next == nil {
		next = bufio.ScanLines
	}
	limits := NewSSEEventLimits(cfg, maxLineSize)
	return func(data []byte, atEOF bool) (int, []byte, error) {
		advance, token, err := next(data, atEOF)
		if err != nil {
			return advance, token, err
		}
		if token != nil {
			if err := limits.observe(token, advance); err != nil {
				return 0, nil, err
			}
		} else if int64(len(data)) > limits.MaxBytes-limits.bytes {
			return 0, nil, limits.exceeded()
		}
		return advance, token, nil
	}
}

// boundedSSELineReader preserves the original bytes (including CRLF and the
// final unterminated line) used by image passthrough. ReadSlice bounds individual
// allocations; oversized/incomplete lines are rejected without forwarding a
// truncated prefix as a successful SSE event.
type BoundedSSELineReader struct {
	reader      *bufio.Reader
	MaxLineSize int             `json:"-" yaml:"-" xml:"-"`
	Limits      *SseEventLimits `json:"-" yaml:"-" xml:"-"`
}

func NewBoundedSSELineReader(reader io.Reader, cfg *config.Config) *BoundedSSELineReader {
	maxLineSize := svc_contracts.DefaultMaxLineSize
	if cfg != nil && cfg.Gateway.MaxLineSize > 0 {
		maxLineSize = cfg.Gateway.MaxLineSize
	}
	return &BoundedSSELineReader{reader: bufio.NewReader(reader), MaxLineSize: maxLineSize, Limits: NewSSEEventLimits(cfg, maxLineSize)}
}

func (r *BoundedSSELineReader) ReadLine() ([]byte, error) {
	var line []byte
	for {
		part, err := r.reader.ReadSlice('\n')
		if len(part) > r.MaxLineSize-len(line) || (len(bytes.TrimRight(part, "\r\n")) != 0 || len(line) != 0) && int64(len(line)+len(part)) > r.Limits.MaxBytes-r.Limits.bytes {
			return nil, r.Limits.exceeded()
		}
		line = append(line, part...)
		if err == bufio.ErrBufferFull {
			continue
		}
		if len(line) > 0 {
			if limitErr := r.Limits.observe(line, len(line)); limitErr != nil {
				return nil, limitErr
			}
		}
		return line, err
	}
}

func (s *AntigravityGatewayService) antigravitySSEConfig() *config.Config {
	if s == nil || s.InternalSettingService == nil {
		return nil
	}
	return s.InternalSettingService.Cfg
}
