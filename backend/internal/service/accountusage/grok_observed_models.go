package accountusage

import (
	context "context"

	errors "errors"
	fmt "fmt"
	xai "github.com/Wei-Shaw/sub2api/internal/pkg/xai"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	io "io"
	slog "log/slog"
	http "net/http"
	strings "strings"
	sync "sync"
	time "time"
)

var grokObservedModelsFlight sync.Map

// scheduleGrokObservedModelsSync best-effort fetches upstream /v1/models for a
// Grok OAuth account and stores IDs in Extra. Never blocks request path long;
// callers should fire-and-forget after successful auth/probe.
func (s *GrokQuotaService) ScheduleGrokObservedModelsSync(account *svc_contracts.Account) {
	if s == nil || account == nil || !account.IsGrokOAuth() || s.InternalAccountRepo == nil {
		return
	}
	id := account.ID
	if _, loaded := grokObservedModelsFlight.LoadOrStore(id, struct{}{}); loaded {
		return
	}
	// Copy credentials for background use.
	acc := *account
	go func() {
		defer grokObservedModelsFlight.Delete(id)
		ctx, cancel := context.WithTimeout(context.Background(), svc_contracts.GrokObservedModelsTimeout)
		defer cancel()
		if err := s.SyncGrokObservedModels(ctx, &acc); err != nil {
			kind, statusCode := grokObservedModelsSyncLogFields(err)
			slog.Debug("grok_observed_models_sync_failed",
				"account_id", id,
				"error_kind", kind,
				"status_code", statusCode,
			)
		}
	}()
}

func (s *GrokQuotaService) SyncGrokObservedModels(ctx context.Context, account *svc_contracts.Account) error {
	if s == nil || account == nil {
		return nil
	}
	started := time.Now().UTC()
	req, proxyURL, err := s.prepareGrokObservedModelsRequest(ctx, account)
	if err != nil {
		return s.finishGrokObservedModelsAttempt(ctx, account, nil, started, err)
	}
	if req == nil {
		return nil
	}
	scope := svc_contracts.GrokCatalogScopeFromRequest(account, req)
	if grokObservedSnapshotFresh(svc_contracts.ParseGrokObservedModels(account.Extra), scope, time.Now().UTC()) {
		return nil
	}
	resp, err := s.HttpUpstream.Do(req, proxyURL, account.ID, account.Concurrency)
	if err != nil {
		return s.finishGrokObservedModelsAttempt(ctx, account, req, started, svc_contracts.NewUpstreamModelSyncUpstreamError("Failed to request upstream model list", err))
	}
	defer func() { _ = resp.Body.Close() }()

	limit := svc_contracts.ResolveModelsListReadLimit(s.Cfg)
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return s.finishGrokObservedModelsAttempt(ctx, account, req, started, svc_contracts.NewUpstreamModelSyncUpstreamError("Failed to read upstream model list", err))
	}
	if int64(len(body)) > limit {
		return s.finishGrokObservedModelsAttempt(ctx, account, req, started, svc_contracts.NewUpstreamModelSyncUpstreamError("Upstream model list response is too large", fmt.Errorf("response exceeds %d bytes", limit)))
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return s.finishGrokObservedModelsAttempt(ctx, account, req, started, &svc_contracts.UpstreamModelSyncError{
			Kind:       svc_contracts.UpstreamModelSyncErrorUpstream,
			Message:    fmt.Sprintf("Upstream model list request failed with HTTP %d", resp.StatusCode),
			StatusCode: resp.StatusCode,
			Err:        fmt.Errorf("upstream model list returned HTTP %d", resp.StatusCode),
		})
	}
	ids, err := ExtractGrokModelIDsFromModelsBody(body)
	if err != nil {
		if errors.Is(err, svc_contracts.ErrGrokCatalogEmpty) {
			return s.finishGrokObservedModelsAttempt(ctx, account, req, started, svc_contracts.NewUpstreamModelSyncUpstreamError("Upstream returned no supported models", err))
		}
		return s.finishGrokObservedModelsAttempt(ctx, account, req, started, svc_contracts.NewUpstreamModelSyncUpstreamError("Upstream model list response was not valid JSON", err))
	}
	if len(ids) == 0 {
		return s.finishGrokObservedModelsAttempt(ctx, account, req, started, svc_contracts.NewUpstreamModelSyncUpstreamError("Upstream returned no supported models", svc_contracts.ErrGrokCatalogEmpty))
	}
	observation := svc_contracts.BuildGrokCatalogObservation(account, req, started, ids, nil)
	if err := s.saveGrokObservedObservation(ctx, account, &observation); err != nil {
		return svc_contracts.NewUpstreamModelSyncInternalError("Failed to save upstream model catalog", err)
	}
	return nil
}

func (s *GrokQuotaService) prepareGrokObservedModelsRequest(ctx context.Context, account *svc_contracts.Account) (*http.Request, string, error) {
	token := strings.TrimSpace(account.GetGrokAccessToken())
	if token == "" && s.TokenProvider != nil {
		// Best-effort warm; avoid forcing refresh storms.
		if at, err := s.TokenProvider.GetAccessToken(ctx, account); err == nil {
			token = strings.TrimSpace(at)
		}
	}
	if token == "" {
		return nil, "", svc_contracts.NewUpstreamModelSyncConfigError("No Grok access token is available", nil)
	}
	baseURL := strings.TrimSpace(account.GetGrokBaseURL())
	if s.settingService != nil {
		baseURL = strings.TrimSpace(s.settingService.ResolveGrokBaseURL(ctx, account))
	}
	if baseURL == "" {
		baseURL = xai.DefaultCLIBaseURL
	}
	validator, err := svc_contracts.GrokBaseURLValidator(account, s.Cfg)
	if err != nil {
		return nil, "", svc_contracts.NewUpstreamModelSyncConfigError("Invalid Grok base URL", err)
	}
	validatedBaseURL, err := validator(baseURL)
	if err != nil {
		return nil, "", svc_contracts.NewUpstreamModelSyncConfigError("Invalid Grok base URL", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, svc_contracts.BuildOpenAIModelsURL(validatedBaseURL), nil)
	if err != nil {
		return nil, "", svc_contracts.NewUpstreamModelSyncConfigError("Invalid Grok model list URL", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", svc_contracts.DefaultGrokUpstreamUserAgent())
	if account.IsGrokOAuth() {
		svc_contracts.ApplyGrokCLIHeaders(req.Header)
		if svc_contracts.IsGrokCLIProxyTarget(req.URL.String()) {
			if userID := strings.TrimSpace(account.GetCredential("sub")); userID != "" {
				req.Header.Set("X-UserID", userID)
			}
			if email := strings.TrimSpace(account.GetCredential("email")); email != "" {
				req.Header.Set("X-Email", email)
			}
		}
	}
	account.ApplyHeaderOverrides(req.Header)

	proxyURL := ""
	if s.ProxyRepo != nil && account.ProxyID != nil {
		if p, err := s.ProxyRepo.GetByID(ctx, *account.ProxyID); err == nil && p != nil {
			proxyURL = p.URL()
		}
	}
	if s.HttpUpstream == nil {
		return nil, "", nil
	}
	return req, proxyURL, nil
}

func (s *GrokQuotaService) finishGrokObservedModelsAttempt(ctx context.Context, account *svc_contracts.Account, req *http.Request, started time.Time, cause error) error {
	observation := svc_contracts.BuildGrokCatalogObservation(account, req, started, nil, cause)
	if err := s.saveGrokObservedObservation(ctx, account, &observation); err != nil {
		slog.Warn("grok model catalog observation was not saved",
			"account_id", account.ID,
			"error", err,
		)
	}
	return cause
}

func (s *GrokQuotaService) saveGrokObservedObservation(ctx context.Context, account *svc_contracts.Account, observation *svc_contracts.GrokCatalogObservation) error {
	if s == nil || account == nil || account.ID <= 0 || observation == nil || s.InternalAccountRepo == nil {
		return nil
	}
	snap, err := svc_contracts.PersistGrokCatalogObservation(ctx, s.InternalAccountRepo, account.ID, *observation)
	if err != nil {
		return err
	}
	svc_contracts.RememberGrokObservedSnapshot(account, snap)
	return nil
}

func ExtractGrokModelIDsFromModelsBody(body []byte) ([]string, error) {
	return svc_contracts.ParseGrokCatalogModelIDs(body)
}

func grokObservedModelsSyncLogFields(err error) (string, int) {
	var syncErr *svc_contracts.UpstreamModelSyncError
	if errors.As(err, &syncErr) {
		return string(syncErr.Kind), syncErr.StatusCode
	}
	return "transport", 0
}

func grokObservedSnapshotFresh(snap *svc_contracts.GrokObservedModelsSnapshot, scope *svc_contracts.GrokCatalogScope, now time.Time) bool {
	if snap == nil || scope == nil || strings.TrimSpace(scope.Fingerprint) == "" || !svc_contracts.GrokCatalogHasModelID(snap.Models) {
		return false
	}
	if snap.Scope == nil || snap.Scope.Fingerprint != scope.Fingerprint {
		return false
	}
	fetched, ok := svc_contracts.ParseGrokCatalogTimestamp(snap.FetchedAt)
	if !ok || fetched.After(now) {
		return false
	}
	return now.Sub(fetched) < svc_contracts.GrokObservedModelsTTL
}
