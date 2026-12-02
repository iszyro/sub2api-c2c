package gateway

import (
	context "context"
	errors "errors"
	logger "github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	zap "go.uber.org/zap"
	sync "sync"
	time "time"
)

const (
	defaultOpenAIProxyStreamFailureThreshold  = 2
	defaultOpenAIProxyStreamFailureWindow     = time.Minute
	defaultOpenAIProxyStreamQuarantineTTL     = 10 * time.Minute
	defaultOpenAIProxyStreamCircuitMaxEntries = 4096
	// defaultOpenAIProxyStreamFailureCollapse merges disconnects that land
	// within this interval into a single failure event. One proxy or HTTP/2
	// connection loss kills every stream multiplexed on it at the same
	// moment; counting each stream separately would trip the breaker from a
	// single upstream event (#5056).
	defaultOpenAIProxyStreamFailureCollapse = 3 * time.Second
	// openAIProxyStreamFailOpenLogInterval rate-limits the fail-open warning
	// so an outage-mode burst does not flood the log.
	openAIProxyStreamFailOpenLogInterval = 5 * time.Second
)

type OpenAIProxyStreamCircuitSettings struct {
	InternalDisabled         bool          `json:"-" yaml:"-" xml:"-"`
	InternalFailureThreshold int           `json:"-" yaml:"-" xml:"-"`
	FailureWindow            time.Duration `json:"-" yaml:"-" xml:"-"`
	QuarantineTTL            time.Duration `json:"-" yaml:"-" xml:"-"`
	CollapseInterval         time.Duration `json:"-" yaml:"-" xml:"-"`
	MaxEntries               int           `json:"-" yaml:"-" xml:"-"`
}

type OpenAIProxyStreamCircuitEntry struct {
	failureCount  int
	windowStart   time.Time
	lastFailureAt time.Time
	blockedUntil  time.Time
	lastTouched   time.Time
}

// openAIProxyStreamCircuit is an in-process, proxy-ID keyed circuit. It is
// intentionally bounded and ephemeral: a restart clears observations, while a
// tripped entry expires automatically after its TTL.
type OpenAIProxyStreamCircuit struct {
	Mu       sync.Mutex `json:"-" yaml:"-" xml:"-"`
	settings OpenAIProxyStreamCircuitSettings
	Entries  map[int64]OpenAIProxyStreamCircuitEntry `json:"-" yaml:"-" xml:"-"`
}

func resolveOpenAIProxyStreamCircuitSettings(s *OpenAIGatewayService) OpenAIProxyStreamCircuitSettings {
	settings := OpenAIProxyStreamCircuitSettings{
		InternalFailureThreshold: defaultOpenAIProxyStreamFailureThreshold,
		FailureWindow:            defaultOpenAIProxyStreamFailureWindow,
		QuarantineTTL:            defaultOpenAIProxyStreamQuarantineTTL,
		CollapseInterval:         defaultOpenAIProxyStreamFailureCollapse,
		MaxEntries:               defaultOpenAIProxyStreamCircuitMaxEntries,
	}
	if s == nil || s.Cfg == nil {
		return settings
	}
	cfg := s.Cfg.Gateway.OpenAIProxyStreamCircuit
	settings.InternalDisabled = cfg.Disabled
	if cfg.FailureThreshold > 0 {
		settings.InternalFailureThreshold = cfg.FailureThreshold
	}
	if cfg.WindowSeconds > 0 {
		settings.FailureWindow = time.Duration(cfg.WindowSeconds) * time.Second
	}
	if cfg.TTLSeconds > 0 {
		settings.QuarantineTTL = time.Duration(cfg.TTLSeconds) * time.Second
	}
	return settings
}

func NewOpenAIProxyStreamCircuit(settings OpenAIProxyStreamCircuitSettings) *OpenAIProxyStreamCircuit {
	if settings.InternalFailureThreshold <= 0 {
		settings.InternalFailureThreshold = defaultOpenAIProxyStreamFailureThreshold
	}
	if settings.FailureWindow <= 0 {
		settings.FailureWindow = defaultOpenAIProxyStreamFailureWindow
	}
	if settings.QuarantineTTL <= 0 {
		settings.QuarantineTTL = defaultOpenAIProxyStreamQuarantineTTL
	}
	if settings.MaxEntries <= 0 {
		settings.MaxEntries = defaultOpenAIProxyStreamCircuitMaxEntries
	}
	if settings.CollapseInterval < 0 {
		settings.CollapseInterval = 0
	}
	return &OpenAIProxyStreamCircuit{
		settings: settings,
		Entries:  make(map[int64]OpenAIProxyStreamCircuitEntry),
	}
}

func (s *OpenAIGatewayService) getOpenAIProxyStreamCircuit() *OpenAIProxyStreamCircuit {
	if s == nil {
		return nil
	}
	s.openaiProxyStreamCircuitOnce.Do(func() {
		if s.OpenaiProxyStreamCircuit == nil {
			s.OpenaiProxyStreamCircuit = NewOpenAIProxyStreamCircuit(resolveOpenAIProxyStreamCircuitSettings(s))
		}
	})
	return s.OpenaiProxyStreamCircuit
}

func (c *OpenAIProxyStreamCircuit) RecordFailure(proxyID int64, now time.Time) (bool, time.Time) {
	if c == nil || c.settings.InternalDisabled || proxyID <= 0 {
		return false, time.Time{}
	}
	c.Mu.Lock()
	defer c.Mu.Unlock()

	entry, exists := c.Entries[proxyID]
	if exists && now.Before(entry.blockedUntil) {
		entry.lastTouched = now
		c.Entries[proxyID] = entry
		return false, entry.blockedUntil
	}
	if !exists {
		c.ensureCapacityLocked(now)
	}
	if entry.windowStart.IsZero() || now.Before(entry.windowStart) || now.Sub(entry.windowStart) > c.settings.FailureWindow {
		entry.failureCount = 0
		entry.windowStart = now
		entry.blockedUntil = time.Time{}
	}
	// Collapse a burst of disconnects into one failure event: when a proxy or
	// a multiplexed HTTP/2 connection dies, every in-flight stream reports the
	// same underlying incident within moments of each other.
	if c.settings.CollapseInterval > 0 && !entry.lastFailureAt.IsZero() &&
		now.Sub(entry.lastFailureAt) >= 0 && now.Sub(entry.lastFailureAt) < c.settings.CollapseInterval {
		entry.lastTouched = now
		c.Entries[proxyID] = entry
		return false, time.Time{}
	}
	entry.failureCount++
	entry.lastFailureAt = now
	entry.lastTouched = now
	tripped := entry.failureCount >= c.settings.InternalFailureThreshold
	if tripped {
		entry.blockedUntil = now.Add(c.settings.QuarantineTTL)
	}
	c.Entries[proxyID] = entry
	return tripped, entry.blockedUntil
}

func (c *OpenAIProxyStreamCircuit) RecordSuccess(proxyID int64) bool {
	if c == nil || proxyID <= 0 {
		return false
	}
	c.Mu.Lock()
	defer c.Mu.Unlock()
	if _, ok := c.Entries[proxyID]; !ok {
		return false
	}
	delete(c.Entries, proxyID)
	return true
}

func (c *OpenAIProxyStreamCircuit) IsBlocked(proxyID int64, now time.Time) bool {
	if c == nil || c.settings.InternalDisabled || proxyID <= 0 {
		return false
	}
	c.Mu.Lock()
	defer c.Mu.Unlock()
	entry, ok := c.Entries[proxyID]
	if !ok || entry.blockedUntil.IsZero() {
		return false
	}
	if !now.Before(entry.blockedUntil) {
		delete(c.Entries, proxyID)
		return false
	}
	return true
}

// activeBlockCount reports how many proxies are currently quarantined. It
// gates the fail-open retry: a "no available accounts" selection result only
// warrants a second, quarantine-blind pass when the circuit is actually
// withholding capacity.
func (c *OpenAIProxyStreamCircuit) ActiveBlockCount(now time.Time) int {
	if c == nil || c.settings.InternalDisabled {
		return 0
	}
	c.Mu.Lock()
	defer c.Mu.Unlock()
	count := 0
	for _, entry := range c.Entries {
		if !entry.blockedUntil.IsZero() && now.Before(entry.blockedUntil) {
			count++
		}
	}
	return count
}

func (c *OpenAIProxyStreamCircuit) ensureCapacityLocked(now time.Time) {
	if len(c.Entries) < c.settings.MaxEntries {
		return
	}
	for proxyID, entry := range c.Entries {
		staleObservation := entry.blockedUntil.IsZero() && now.Sub(entry.lastTouched) > c.settings.FailureWindow
		expiredQuarantine := !entry.blockedUntil.IsZero() && !now.Before(entry.blockedUntil)
		if staleObservation || expiredQuarantine {
			delete(c.Entries, proxyID)
		}
	}
	if len(c.Entries) < c.settings.MaxEntries {
		return
	}
	var oldestProxyID int64
	var oldest time.Time
	for proxyID, entry := range c.Entries {
		if oldestProxyID == 0 || entry.lastTouched.Before(oldest) {
			oldestProxyID = proxyID
			oldest = entry.lastTouched
		}
	}
	if oldestProxyID > 0 {
		delete(c.Entries, oldestProxyID)
	}
}

func openAIProxyStreamCircuitProxyID(account *svc_contracts.Account) (int64, bool) {
	if account == nil || account.Platform != svc_contracts.PlatformOpenAI || account.ProxyID == nil || *account.ProxyID <= 0 {
		return 0, false
	}
	return *account.ProxyID, true
}

func (s *OpenAIGatewayService) recordOpenAIProxyStreamDisconnect(account *svc_contracts.Account, streamErr error, upstreamRequestID string) {
	proxyID, ok := openAIProxyStreamCircuitProxyID(account)
	if !ok || streamErr == nil || errors.Is(streamErr, context.Canceled) || errors.Is(streamErr, context.DeadlineExceeded) {
		return
	}
	circuit := s.getOpenAIProxyStreamCircuit()
	tripped, until := circuit.RecordFailure(proxyID, time.Now())
	if !tripped {
		return
	}
	logger.L().With(zap.String("component", "service.openai_gateway")).Warn(
		"openai.proxy_quarantined_stream_disconnect",
		zap.Int64("proxy_id", proxyID),
		zap.Int64("account_id", account.ID),
		zap.Time("until", until),
		zap.String("upstream_request_id", upstreamRequestID),
		zap.String("error", svc_contracts.InternalSanitizeUpstreamErrorMessage(streamErr.Error())),
	)
}

func (s *OpenAIGatewayService) clearOpenAIProxyStreamDisconnect(account *svc_contracts.Account) {
	proxyID, ok := openAIProxyStreamCircuitProxyID(account)
	if !ok {
		return
	}
	if circuit := s.getOpenAIProxyStreamCircuit(); circuit != nil {
		circuit.RecordSuccess(proxyID)
	}
}

// openAIProxyStreamQuarantineBypassKey marks a selection pass that must ignore
// proxy quarantine. It is set for the second, fail-open selection attempt when
// the first pass found no available account while the circuit was withholding
// proxies: a degraded proxy is strictly better than answering 502 (#5056).
type OpenAIProxyStreamQuarantineBypassKey struct{}

func WithOpenAIProxyStreamQuarantineBypass(ctx context.Context) context.Context {
	return context.WithValue(ctx, OpenAIProxyStreamQuarantineBypassKey{}, true)
}

func openAIProxyStreamQuarantineBypassed(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	bypassed, _ := ctx.Value(OpenAIProxyStreamQuarantineBypassKey{}).(bool)
	return bypassed
}

func (s *OpenAIGatewayService) IsOpenAIProxyStreamQuarantined(ctx context.Context, account *svc_contracts.Account) bool {
	proxyID, ok := openAIProxyStreamCircuitProxyID(account)
	if !ok {
		return false
	}
	if openAIProxyStreamQuarantineBypassed(ctx) {
		return false
	}
	circuit := s.getOpenAIProxyStreamCircuit()
	return circuit != nil && circuit.IsBlocked(proxyID, time.Now())
}

// logOpenAIProxyStreamQuarantineFailOpen emits a rate-limited warning when a
// selection pass had to re-admit quarantined proxies to serve at all.
func (s *OpenAIGatewayService) logOpenAIProxyStreamQuarantineFailOpen(requestedModel string, blockedProxies int) {
	now := time.Now().UnixNano()
	last := s.openaiProxyStreamFailOpenLogAt.Load()
	if now-last < int64(openAIProxyStreamFailOpenLogInterval) ||
		!s.openaiProxyStreamFailOpenLogAt.CompareAndSwap(last, now) {
		return
	}
	logger.L().With(zap.String("component", "service.openai_gateway")).Warn(
		"openai.proxy_stream_quarantine_fail_open",
		zap.Int("blocked_proxies", blockedProxies),
		zap.String("model", requestedModel),
	)
}
