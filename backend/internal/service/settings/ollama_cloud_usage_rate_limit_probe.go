package settings

import (
	context "context"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	time "time"
)

const (
	// ollamaCloudUsageProbeTimeout bounds one detached probe task. It must exceed
	// the underlying settings-HTML request timeout.
	ollamaCloudUsageProbeTimeout = 45 * time.Second

	// ollamaCloudUsageProbeMaxQueue bounds queued (not yet serviced) probe
	// requests. A duplicate request for an already-queued account still merges
	// into the latest callback even when the queue is full.
	OllamaCloudUsageProbeMaxQueue = 256

	// ollamaCloudUsageProbeGroupRetention bounds how long finished probe results
	// are retained for coalescing before being pruned.
	ollamaCloudUsageProbeGroupRetention = 2 * OllamaCloudUsageManualRefreshInterval
)

// ollamaCloudUsageProbeRequest is one queued, per-account probe request.
type OllamaCloudUsageProbeRequest struct {
	accountID   int64
	onExhausted svc_contracts.OllamaCloudUsageRateLimitProbeCallback
}

// ollamaCloudUsageProbeGroupEntry is the most recent probe fetch outcome for an
// api_key group, kept briefly so coalesced members reuse the same upstream result
// instead of each issuing its own fetch.
type OllamaCloudUsageProbeGroupEntry struct {
	AttemptAt        time.Time                 `json:"-" yaml:"-" xml:"-"`
	InternalSnapshot *OllamaCloudUsageSnapshot `json:"-" yaml:"-" xml:"-"`
}

// ScheduleOllamaCloudUsageRateLimitProbe schedules an asynchronous probe of the
// account's Ollama Cloud usage and reports whether the request was accepted. It
// never blocks on network or DB work: it only records the request for the
// background coordinator and returns, so it is safe to call from a model-429 path.
// The probe runs under a detached, timeout-bounded context derived from the
// service lifecycle.
//
// Accepted == true means the request was queued, not that a result will follow:
// an ineligible account quietly yields no callback. Accepted == false means the
// service is not running (not started / stopped) or the queue is full for a brand
// new account; a duplicate for an already-queued account is always merged.
func (s *OllamaCloudUsageService) ScheduleOllamaCloudUsageRateLimitProbe(
	accountID int64,
	onExhausted svc_contracts.OllamaCloudUsageRateLimitProbeCallback,
) bool {
	if s == nil || onExhausted == nil || accountID <= 0 {
		return false
	}
	s.mu.Lock()
	running := s.started && !s.stopped
	s.mu.Unlock()
	if !running {
		return false
	}

	s.probeMu.Lock()
	// Coalesce a duplicate for the same account first (keep the latest callback)
	// so a full queue still accepts a merge.
	for i := range s.probeQueue {
		if s.probeQueue[i].accountID == accountID {
			s.probeQueue[i].onExhausted = onExhausted
			s.probeMu.Unlock()
			s.wakeProbeLoop()
			return true
		}
	}
	if len(s.probeQueue) >= OllamaCloudUsageProbeMaxQueue {
		s.probeMu.Unlock()
		return false
	}
	s.probeQueue = append(s.probeQueue, OllamaCloudUsageProbeRequest{
		accountID:   accountID,
		onExhausted: onExhausted,
	})
	s.probeMu.Unlock()

	s.wakeProbeLoop()
	return true
}

// wakeProbeLoop nudges the coordinator; a dropped wake is safe because the
// coordinator re-checks the queue after every wake.
func (s *OllamaCloudUsageService) wakeProbeLoop() {
	if s == nil {
		return
	}
	select {
	case s.probeWake <- struct{}{}:
	default:
	}
}

// probeLoop is the single background worker. It is added to the service WaitGroup
// in Start and returns when parentCtx is cancelled in Stop, so Stop waits for any
// in-flight probe (including a bounded callback) to finish under its own timeout.
func (s *OllamaCloudUsageService) probeLoop() {
	defer s.wg.Done()
	for {
		s.probeMu.Lock()
		if len(s.probeQueue) == 0 {
			s.probeMu.Unlock()
			select {
			case <-s.probeWake:
			case <-s.parentCtx.Done():
				return
			}
			continue
		}
		batch := s.probeQueue
		s.probeQueue = nil
		s.probeMu.Unlock()

		for _, req := range batch {
			if s.parentCtx.Err() != nil {
				return
			}
			ctx, cancel := context.WithTimeout(s.parentCtx, ollamaCloudUsageProbeTimeout)
			s.runOllamaCloudUsageProbe(ctx, req.accountID, req.onExhausted)
			cancel()
		}
	}
}

func (s *OllamaCloudUsageService) probeGroupResult(key string) (OllamaCloudUsageProbeGroupEntry, bool) {
	if s == nil {
		return OllamaCloudUsageProbeGroupEntry{}, false
	}
	s.probeMu.Lock()
	defer s.probeMu.Unlock()
	entry, ok := s.probeGroups[key]
	return entry, ok
}

func (s *OllamaCloudUsageService) storeProbeGroupResult(key string, entry OllamaCloudUsageProbeGroupEntry) {
	if s == nil {
		return
	}
	s.probeMu.Lock()
	defer s.probeMu.Unlock()
	if s.probeGroups == nil {
		s.probeGroups = make(map[string]OllamaCloudUsageProbeGroupEntry)
	}
	pruneAt := entry.AttemptAt.Add(-ollamaCloudUsageProbeGroupRetention)
	for groupKey, existing := range s.probeGroups {
		if existing.AttemptAt.Before(pruneAt) {
			delete(s.probeGroups, groupKey)
		}
	}
	s.probeGroups[key] = entry
}

// runOllamaCloudUsageProbe resolves the account and, when appropriate, performs a
// controlled group refresh and reports exhaustion. All decisions are best-effort;
// ineligible/missing-session accounts, transient failures, backoff and
// non-exhaustion are skipped silently.
//
// This is a 429-event recovery query: it deliberately runs regardless of the
// periodic auto_refresh switch (a model was just refused, so a one-off read is
// warranted even when auto-refresh is off). It still respects the presence of a
// configured session/cookie and any scrape-429 failure backoff.
func (s *OllamaCloudUsageService) runOllamaCloudUsageProbe(
	ctx context.Context,
	accountID int64,
	onExhausted svc_contracts.OllamaCloudUsageRateLimitProbeCallback,
) {
	if s == nil || s.accountRepo == nil || onExhausted == nil || ctx.Err() != nil {
		return
	}
	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil || account == nil {
		return
	}
	if !svc_contracts.IsOllamaCloudUsageAccount(account) {
		return
	}
	// Resolve the api_key group so the account sees the group's managed session
	// and most recent snapshot even when it is not the row that last refreshed.
	if err := s.ResolveAccounts(ctx, []*svc_contracts.Account{account}); err != nil {
		return
	}
	if !ollamaCloudUsageConfigured(account) {
		return
	}
	key, valid := svc_contracts.OllamaCloudUsageGroupFingerprint(account)
	if !valid {
		return
	}

	window := OllamaCloudUsageManualRefreshInterval
	accountSnapshot := DecodeOllamaCloudUsageSnapshot(account.Extra)
	cached, hasCached := s.probeGroupResult(key)

	// The most recent observation wins, so an older success never masks a newer
	// one (success or failure) and never drives a stale exhaustion report.
	now := s.currentTime()
	if newest := OllamaCloudUsageProbeNewestSuccess(accountSnapshot, cached, hasCached, now, window); newest != nil {
		maybeOllamaCloudUsageProbeExhaustion(ctx, accountID, newest, s.currentTime(), window, onExhausted)
		return
	}

	// Failure backoff: a model 429 must not bypass a scrape 429's NextRefreshAt.
	if horizon := ollamaCloudUsageProbeBackoffHorizon(accountSnapshot, cached, hasCached); !horizon.IsZero() && now.Before(horizon) {
		return
	}
	// 30s group cooldown after the most recent group attempt.
	if hasCached && now.Before(cached.AttemptAt.Add(window)) {
		return
	}

	settings, settingsErr := s.GetSettings(ctx)
	if settingsErr != nil {
		return
	}
	fetched, refreshErr := s.RefreshAccount(ctx, accountID, settings, false)
	// A nil success means refreshAccount piggybacked on a singleflight run owned
	// by another request (a timed-cycle refresh or a sibling probe). That owner
	// already stored the group result, so this no-op must not be recorded as a
	// fresh attempt (it would wrongly start a 30s group cooldown or mask state).
	if refreshErr == nil && fetched == nil {
		return
	}
	// Evaluate against when the fetch actually completed: a reset that rolled over
	// during a slow fetch must not be reported as still-future, and the group
	// cooldown must not start before the attempt finished.
	doneNow := s.currentTime()
	s.storeProbeGroupResult(key, OllamaCloudUsageProbeGroupEntry{AttemptAt: doneNow, InternalSnapshot: fetched})
	if refreshErr != nil {
		return
	}
	maybeOllamaCloudUsageProbeExhaustion(ctx, accountID, fetched, doneNow, window, onExhausted)
}

// ollamaCloudUsageProbeObservedAt returns the wall-clock time at which a snapshot
// was actually observed: FetchedAt for a success (a failure carries a stale
// FetchedAt copied from a prior success), otherwise LastAttemptAt.
func ollamaCloudUsageProbeObservedAt(snapshot *OllamaCloudUsageSnapshot) (time.Time, bool) {
	if snapshot == nil {
		return time.Time{}, false
	}
	if snapshot.Status == OllamaCloudUsageStatusOK && snapshot.FetchedAt != nil && !snapshot.FetchedAt.IsZero() {
		return snapshot.FetchedAt.UTC(), true
	}
	if !snapshot.LastAttemptAt.IsZero() {
		return snapshot.LastAttemptAt.UTC(), true
	}
	return time.Time{}, false
}

// ollamaCloudUsageProbeNewestSuccess returns the most recent observation when it
// is a fresh, successful snapshot that may feed the exhaustion decision, or nil
// otherwise. The candidate with the latest actual observation time is picked, so
// neither the account row nor the coordinator cache is unconditionally preferred,
// and a newer failure (or an unknown recent attempt) suppresses an older success
// rather than letting it drive a stale exhaustion report.
func OllamaCloudUsageProbeNewestSuccess(
	accountSnapshot *OllamaCloudUsageSnapshot,
	cached OllamaCloudUsageProbeGroupEntry,
	hasCached bool,
	now time.Time,
	window time.Duration,
) *OllamaCloudUsageSnapshot {
	var newest *OllamaCloudUsageSnapshot
	var newestAt time.Time
	consider := func(snapshot *OllamaCloudUsageSnapshot) {
		if snapshot == nil {
			return
		}
		at, ok := ollamaCloudUsageProbeObservedAt(snapshot)
		if !ok {
			return
		}
		if newest == nil || at.After(newestAt) {
			newest = snapshot
			newestAt = at
		}
	}
	consider(accountSnapshot)
	if hasCached {
		if cached.InternalSnapshot != nil {
			consider(cached.InternalSnapshot)
		} else if !cached.AttemptAt.IsZero() && (newest == nil || cached.AttemptAt.After(newestAt)) {
			// The most recent group attempt produced no snapshot (an errored
			// fetch); it supersedes any older success.
			newest = nil
			newestAt = cached.AttemptAt
		}
	}
	if newest == nil || newest.Status != OllamaCloudUsageStatusOK {
		return nil
	}
	if newest.FetchedAt == nil || newest.FetchedAt.IsZero() || newest.FetchedAt.Before(now.Add(-window)) {
		return nil
	}
	return newest
}

// ollamaCloudUsageProbeBackoffHorizon returns the furthest NextRefreshAt among
// failed/unauthorized snapshots (the account's persisted one and the coordinator's
// most recent group outcome), or the zero time when no failure backoff is in force.
func ollamaCloudUsageProbeBackoffHorizon(
	accountSnapshot *OllamaCloudUsageSnapshot,
	cached OllamaCloudUsageProbeGroupEntry,
	hasCached bool,
) time.Time {
	var horizon time.Time
	consider := func(snapshot *OllamaCloudUsageSnapshot) {
		if snapshot == nil {
			return
		}
		if snapshot.Status != OllamaCloudUsageStatusFailed && snapshot.Status != OllamaCloudUsageStatusUnauthorized {
			return
		}
		if snapshot.NextRefreshAt.IsZero() {
			return
		}
		if horizon.IsZero() || snapshot.NextRefreshAt.After(horizon) {
			horizon = snapshot.NextRefreshAt.UTC()
		}
	}
	consider(accountSnapshot)
	if hasCached {
		consider(cached.InternalSnapshot)
	}
	return horizon
}

// maybeOllamaCloudUsageProbeExhaustion invokes onExhausted only when the snapshot
// is a fresh, successful, genuinely exhausted one (per
// ollamaCloudUsageExhaustionResetAt). Non-exhausted or unusable snapshots yield
// no callback.
func maybeOllamaCloudUsageProbeExhaustion(
	ctx context.Context,
	accountID int64,
	snapshot *OllamaCloudUsageSnapshot,
	now time.Time,
	window time.Duration,
	onExhausted svc_contracts.OllamaCloudUsageRateLimitProbeCallback,
) {
	if snapshot == nil || onExhausted == nil {
		return
	}
	resetAt, exhausted := OllamaCloudUsageExhaustionResetAt(snapshot, now, now.Add(-window))
	if !exhausted {
		return
	}
	if ctx.Err() != nil {
		// Probe was cancelled/stopped: do not deliver a stale callback.
		return
	}
	onExhausted(accountID, resetAt)
}
