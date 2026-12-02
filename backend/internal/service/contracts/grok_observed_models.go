package contracts

import (
	json "encoding/json"
	errors "errors"

	http "net/http"
	strings "strings"

	time "time"
)

const (
	GrokObservedModelsExtraKey = "grok_observed_models"
	GrokObservedModelsTTL      = 6 * time.Hour
	GrokObservedModelsTimeout  = 15 * time.Second
)

type InternalGrokObservedModelsSnapshot = GrokObservedModelsSnapshot

func ParseGrokObservedModels(extra map[string]any) *InternalGrokObservedModelsSnapshot {
	if extra == nil {
		return nil
	}
	raw, ok := extra[GrokObservedModelsExtraKey]
	if !ok || raw == nil {
		return nil
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var snap InternalGrokObservedModelsSnapshot
	if err := json.Unmarshal(b, &snap); err != nil {
		return nil
	}
	if len(snap.Models) == 0 && snap.LastAttempt == nil {
		return nil
	}
	return &snap
}

func BuildGrokCatalogObservation(account *Account, req *http.Request, started time.Time, models []string, cause error) GrokCatalogObservation {
	finished := time.Now().UTC()
	if !started.IsZero() && finished.Before(started) {
		finished = started
	}
	if started.IsZero() {
		started = finished
	}
	attempt := GrokCatalogAttempt{
		StartedAt:  started.UTC().Format(time.RFC3339Nano),
		FinishedAt: finished.UTC().Format(time.RFC3339Nano),
		Scope:      GrokCatalogScopeFromRequest(account, req),
	}
	if cause == nil {
		attempt.Status = GrokCatalogStatusSuccess
		return GrokCatalogObservation{Models: append([]string(nil), models...), Attempt: attempt}
	}
	attempt.Status = GrokCatalogStatusFailed
	attempt.ErrorCode = grokCatalogErrorCode(cause)
	return GrokCatalogObservation{Attempt: attempt}
}

func GrokCatalogScopeFromRequest(account *Account, req *http.Request) *GrokCatalogScope {
	if account == nil || req == nil || req.URL == nil {
		return nil
	}
	scope, err := NewGrokCatalogScope(account.ID, account.Type, req.URL.String())
	if err != nil {
		return nil
	}
	return scope
}

func grokCatalogErrorCode(err error) string {
	if errors.Is(err, ErrGrokCatalogEmpty) {
		return "empty_catalog"
	}
	var syncErr *UpstreamModelSyncError
	if !errors.As(err, &syncErr) {
		return "transport"
	}
	switch syncErr.Kind {
	case UpstreamModelSyncErrorConfiguration, UpstreamModelSyncErrorUnsupported:
		return "configuration"
	case UpstreamModelSyncErrorInternal:
		return "persistence"
	}
	switch {
	case strings.Contains(syncErr.Message, "too large"):
		return "too_large"
	case strings.Contains(syncErr.Message, "no supported models"):
		return "empty_catalog"
	case strings.Contains(syncErr.Message, "not valid JSON"):
		return "invalid_response"
	case syncErr.StatusCode != 0:
		return "http_error"
	default:
		return "transport"
	}
}

func ParseGrokCatalogTimestamp(value string) (time.Time, bool) {
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
		parsed, err := time.Parse(layout, strings.TrimSpace(value))
		if err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

func RememberGrokObservedSnapshot(account *Account, snap *GrokObservedModelsSnapshot) {
	if account == nil || snap == nil {
		return
	}
	raw, err := json.Marshal(snap)
	if err != nil {
		return
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return
	}
	if account.Extra == nil {
		account.Extra = map[string]any{}
	}
	account.Extra[GrokObservedModelsExtraKey] = decoded
}
