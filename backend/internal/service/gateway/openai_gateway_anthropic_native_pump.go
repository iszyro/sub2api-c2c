package gateway

import (
	bufio "bufio"
	errors "errors"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	io "io"
	time "time"
)

// errAnthropicNativeStreamIdle 表示上游流读间隔超时（见上方文件注释）。
var ErrAnthropicNativeStreamIdle = errors.New("stream data interval timeout")

// errAnthropicNativeClientGone 表示等待上游数据期间客户端已离开；泵状态不变，
// 调用方可继续读取。
var ErrAnthropicNativeClientGone = errors.New("client gone")

// anthropicNativeLineEvent 是行泵交付的单次读取结果：line 为一行 SSE 文本，
// err 为 scanner 读错误（流自然结束时 next 返回 io.EOF，不经过本字段）。
type AnthropicNativeLineEvent struct {
	Line string `json:"-" yaml:"-" xml:"-"`
	err  error
}

// anthropicNativeLinePump 以独立 goroutine 泵送 scanner 的行，并对逐行到达
// 间隔施加 interval 上限（<=0 表示禁用，可经 enableInterval 启用）。
type AnthropicNativeLinePump struct {
	Events       chan AnthropicNativeLineEvent `json:"-" yaml:"-" xml:"-"`
	InternalDone chan struct{}                 `json:"-" yaml:"-" xml:"-"`
	Timer        *time.Timer                   `json:"-" yaml:"-" xml:"-"`
	Interval     time.Duration                 `json:"-" yaml:"-" xml:"-"`
	queueBudget  *SseQueueBudget
}

// newAnthropicNativeLinePump 启动泵 goroutine；调用方 defer pump.stop()。
func NewAnthropicNativeLinePump(scanner *bufio.Scanner, interval time.Duration, configs ...*config.Config) *AnthropicNativeLinePump {
	var cfg *config.Config
	if len(configs) > 0 {
		cfg = configs[0]
	}
	p := &AnthropicNativeLinePump{
		Events:       make(chan AnthropicNativeLineEvent, 16),
		InternalDone: make(chan struct{}),
		Interval:     interval,
		queueBudget:  NewSSEQueueBudget(cfg),
	}
	if interval > 0 {
		p.Timer = time.NewTimer(interval)
	}
	go func() {
		defer close(p.Events)
		for scanner.Scan() {
			if !p.queueBudget.InternalAcquire(len(scanner.Bytes()), p.InternalDone) {
				return
			}
			select {
			case p.Events <- AnthropicNativeLineEvent{Line: scanner.Text()}:
			case <-p.InternalDone:
				p.queueBudget.InternalRelease(len(scanner.Bytes()))
				return
			}
		}
		if err := scanner.Err(); err != nil {
			select {
			case p.Events <- AnthropicNativeLineEvent{err: err}:
			case <-p.InternalDone:
			}
		}
	}()
	return p
}

// next 阻塞返回下一行。返回 io.EOF 表示上游正常收流；errAnthropicNativeStreamIdle
// 表示自交付上一行起已过 interval 且没有可交付的行；计时器到期时若已有缓冲的行，
// 优先交付该行，调用方处理事件期间上游送达的数据不会被判为上游空闲。
func (p *AnthropicNativeLinePump) Next() (string, error) {
	return p.NextOrClientGone(nil)
}

// nextOrClientGone 与 next 相同，另在等待期间 clientGone 关闭时返回
// errAnthropicNativeClientGone。clientGone 为 nil 时不监听。
func (p *AnthropicNativeLinePump) NextOrClientGone(clientGone <-chan struct{}) (string, error) {
	var timeoutCh <-chan time.Time
	if p.Timer != nil {
		timeoutCh = p.Timer.C
	}
	select {
	case ev, ok := <-p.Events:
		return p.deliver(ev, ok)
	case <-timeoutCh:
		select {
		case ev, ok := <-p.Events:
			return p.deliver(ev, ok)
		default:
			return "", ErrAnthropicNativeStreamIdle
		}
	case <-clientGone:
		return "", ErrAnthropicNativeClientGone
	}
}

// deliver 交付一次读取结果；ok=false 表示泵 goroutine 已结束。
func (p *AnthropicNativeLinePump) deliver(ev AnthropicNativeLineEvent, ok bool) (string, error) {
	if !ok {
		return "", io.EOF
	}
	if p.queueBudget != nil {
		p.queueBudget.InternalRelease(len(ev.Line))
	}
	p.resetTimer()
	return ev.Line, ev.err
}

// enableInterval 在读间隔上限未启用时以 interval 启用，计时从调用时起算；
// 已启用时不变。只能在调用 next 的 goroutine 中调用。
func (p *AnthropicNativeLinePump) EnableInterval(interval time.Duration) {
	if p.Timer != nil || interval <= 0 {
		return
	}
	p.Interval = interval
	p.Timer = time.NewTimer(interval)
}

// resetTimer 在收到一行后重启间隔计时器。
func (p *AnthropicNativeLinePump) resetTimer() {
	if p.Timer == nil {
		return
	}
	if !p.Timer.Stop() {
		select {
		case <-p.Timer.C:
		default:
		}
	}
	p.Timer.Reset(p.Interval)
}

// stop 终止泵 goroutine。注意：goroutine 若正阻塞在 scanner.Read 上，需由
// 调用方关闭 resp.Body（间隔超时分支已做）才能真正退出。
func (p *AnthropicNativeLinePump) InternalStop() {
	close(p.InternalDone)
	if p.Timer != nil {
		if !p.Timer.Stop() {
			select {
			case <-p.Timer.C:
			default:
			}
		}
	}
}

// anthropicNativeStreamInterval 返回 Anthropic 上游协议转换路径适用的读间隔上限；
// gateway.stream_data_interval_timeout <= 0 时视为禁用。
func anthropicNativeStreamInterval(cfg *config.Config) time.Duration {
	if cfg != nil && cfg.Gateway.StreamDataIntervalTimeout > 0 {
		return time.Duration(cfg.Gateway.StreamDataIntervalTimeout) * time.Second
	}
	return 0
}
