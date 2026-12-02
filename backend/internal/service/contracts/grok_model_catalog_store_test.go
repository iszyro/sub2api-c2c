//go:build unit

package contracts_test

import (
	context "context"
	json "encoding/json"
	errors "errors"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	require "github.com/stretchr/testify/require"
	reflect "reflect"
	sync "sync"
	testing "testing"
)

var errGrokCatalogMemoryInvalidJSON = errors.New("grok model catalog: invalid json")

func TestGrokCatalogPersistMergesAfterConflictWithoutUpdateExtra(t *testing.T) {
	t.Parallel()

	scope := grokCatalogPersistScope(t, 25)
	repo := newGrokCatalogMemoryRepo(&svc_contracts.Account{
		ID:          25,
		Platform:    svc_contracts.PlatformGrok,
		Credentials: map[string]any{"access_token": "token-keep"},
		Extra: map[string]any{
			"unrelated": "keep",
			svc_contracts.GrokObservedModelsExtraKey: map[string]any{
				"models":             []any{"base"},
				"fetched_at":         "2026-10-25T01:00:01Z",
				"success_started_at": "2026-10-25T01:00:00Z",
				"last_attempt": map[string]any{
					"started_at":  "2026-10-25T01:00:00Z",
					"finished_at": "2026-10-25T01:00:01Z",
					"status":      "success",
				},
			},
		},
	})
	repo.conflictsRemaining = 1
	repo.onConflict = func(account *svc_contracts.Account) {
		account.Extra[svc_contracts.GrokObservedModelsExtraKey] = map[string]any{
			"models":             []any{"concurrent"},
			"fetched_at":         "2026-10-25T02:00:01Z",
			"success_started_at": "2026-10-25T02:00:00Z",
			"last_attempt": map[string]any{
				"started_at":  "2026-10-25T02:00:00Z",
				"finished_at": "2026-10-25T02:00:01Z",
				"status":      "success",
			},
		}
	}
	observation := svc_contracts.GrokCatalogObservation{Attempt: svc_contracts.GrokCatalogAttempt{
		StartedAt:  "2026-10-25T04:00:00Z",
		FinishedAt: "2026-10-25T04:00:01Z",
		Status:     "failed",
		ErrorCode:  "transport",
		Scope:      scope,
	}}

	got, err := svc_contracts.PersistGrokCatalogObservation(context.Background(), repo, 25, observation)

	require.NoError(t, err)
	require.Equal(t, []string{"concurrent"}, got.Models)
	require.Equal(t, "2026-10-25T02:00:01Z", got.FetchedAt)
	require.Equal(t, "2026-10-25T02:00:00Z", got.SuccessStartedAt)
	require.Equal(t, "2026-10-25T04:00:00Z", got.LastAttempt.StartedAt)
	require.Equal(t, "failed", got.LastAttempt.Status)
	require.Equal(t, "2026-10-25T04:00:00Z", observation.Attempt.StartedAt)
	require.Equal(t, 2, repo.casCalls)
	require.Equal(t, 2, repo.getCalls)
	require.Zero(t, repo.updateExtraCalls)
	stored, err := repo.GetByID(context.Background(), 25)
	require.NoError(t, err)
	require.Equal(t, "keep", stored.Extra["unrelated"])
	require.Equal(t, "token-keep", stored.Credentials["access_token"])
	snap := svc_contracts.ParseGrokObservedModels(stored.Extra)
	require.Equal(t, []string{"concurrent"}, snap.Models)
	require.Equal(t, "2026-10-25T04:00:01Z", snap.LastAttempt.FinishedAt)
	got.Models[0] = "mutated"
	require.Equal(t, []string{"concurrent"}, svc_contracts.ParseGrokObservedModels(stored.Extra).Models)
}

func TestGrokCatalogPersistStopsAfterThreeConflicts(t *testing.T) {
	t.Parallel()

	scope := grokCatalogPersistScope(t, 25)
	repo := newGrokCatalogMemoryRepo(&svc_contracts.Account{
		ID:       25,
		Platform: svc_contracts.PlatformGrok,
		Extra: map[string]any{
			"unrelated": "keep",
			svc_contracts.GrokObservedModelsExtraKey: map[string]any{
				"models":             []any{"kept"},
				"fetched_at":         "2026-10-25T01:00:01Z",
				"success_started_at": "2026-10-25T01:00:00Z",
			},
		},
	})
	repo.conflictsRemaining = 3

	got, err := svc_contracts.PersistGrokCatalogObservation(context.Background(), repo, 25, grokCatalogPersistSuccess(scope, "2026-10-25T03:00:00Z", "2026-10-25T03:00:01Z", "replacement"))

	require.Nil(t, got)
	require.ErrorIs(t, err, svc_contracts.ErrGrokCatalogConcurrentChange)
	require.Equal(t, 3, repo.getCalls)
	require.Equal(t, 3, repo.casCalls)
	require.Zero(t, repo.updateExtraCalls)
	stored, err := repo.GetByID(context.Background(), 25)
	require.NoError(t, err)
	require.Equal(t, "keep", stored.Extra["unrelated"])
	require.Equal(t, []string{"kept"}, svc_contracts.ParseGrokObservedModels(stored.Extra).Models)
}

func TestGrokCatalogPersistRejectsDeletedMismatchAndMissingCapability(t *testing.T) {
	t.Parallel()

	t.Run("nil repository", func(t *testing.T) {
		t.Parallel()
		got, err := svc_contracts.PersistGrokCatalogObservation(context.Background(), nil, 25, grokCatalogPersistFailure(t, 25))
		require.Nil(t, got)
		require.ErrorIs(t, err, svc_contracts.ErrGrokCatalogSnapshotRepositoryUnavailable)
		require.True(t, infraerrors.IsInternalServer(err))
	})

	t.Run("typed nil repository", func(t *testing.T) {
		t.Parallel()
		var repo *grokCatalogMemoryRepo
		got, err := svc_contracts.PersistGrokCatalogObservation(context.Background(), repo, 25, grokCatalogPersistFailure(t, 25))
		require.Nil(t, got)
		require.ErrorIs(t, err, svc_contracts.ErrGrokCatalogSnapshotRepositoryUnavailable)
	})

	t.Run("capability missing does not update extra", func(t *testing.T) {
		t.Parallel()
		repo := &grokCatalogRepoWithoutCAS{}
		got, err := svc_contracts.PersistGrokCatalogObservation(context.Background(), repo, 25, grokCatalogPersistFailure(t, 25))
		require.Nil(t, got)
		require.ErrorIs(t, err, svc_contracts.ErrGrokCatalogSnapshotRepositoryUnavailable)
		require.Zero(t, repo.getCalls)
		require.Zero(t, repo.updateCalls)
	})

	t.Run("deleted account", func(t *testing.T) {
		t.Parallel()
		repo := newGrokCatalogMemoryRepo(grokCatalogPersistAccount())
		repo.deleted = true
		got, err := svc_contracts.PersistGrokCatalogObservation(context.Background(), repo, 25, grokCatalogPersistSuccess(grokCatalogPersistScope(t, 25), "2026-10-25T03:00:00Z", "2026-10-25T03:00:01Z", "grok-4.7"))
		require.Nil(t, got)
		require.ErrorIs(t, err, svc_contracts.ErrAccountNotFound)
		require.Zero(t, repo.casCalls)
	})

	t.Run("scope account id mismatches", func(t *testing.T) {
		t.Parallel()
		repo := newGrokCatalogMemoryRepo(grokCatalogPersistAccount())
		got, err := svc_contracts.PersistGrokCatalogObservation(context.Background(), repo, 25, grokCatalogPersistSuccess(grokCatalogPersistScope(t, 99), "2026-10-25T03:00:00Z", "2026-10-25T03:00:01Z", "grok-4.7"))
		require.Nil(t, got)
		require.ErrorIs(t, err, svc_contracts.ErrGrokCatalogAccountMismatch)
		require.Zero(t, repo.getCalls)
		require.Zero(t, repo.casCalls)
		stored, err := repo.GetByID(context.Background(), 25)
		require.NoError(t, err)
		require.Equal(t, []string{"kept"}, svc_contracts.ParseGrokObservedModels(stored.Extra).Models)
		require.Equal(t, "keep", stored.Extra["unrelated"])
	})

	t.Run("loaded account id mismatches", func(t *testing.T) {
		t.Parallel()
		repo := &grokCatalogMismatchedIDRepo{grokCatalogMemoryRepo: newGrokCatalogMemoryRepo(grokCatalogPersistAccount())}
		got, err := svc_contracts.PersistGrokCatalogObservation(context.Background(), repo, 25, grokCatalogPersistFailure(t, 25))
		require.Nil(t, got)
		require.ErrorIs(t, err, svc_contracts.ErrGrokCatalogAccountMismatch)
		require.Zero(t, repo.casCalls)
		require.Equal(t, []string{"kept"}, svc_contracts.ParseGrokObservedModels(repo.account.Extra).Models)
	})

	t.Run("platform mismatches", func(t *testing.T) {
		t.Parallel()
		account := grokCatalogPersistAccount()
		account.Platform = svc_contracts.PlatformOpenAI
		repo := newGrokCatalogMemoryRepo(account)
		got, err := svc_contracts.PersistGrokCatalogObservation(context.Background(), repo, 25, grokCatalogPersistFailure(t, 25))
		require.Nil(t, got)
		require.ErrorIs(t, err, svc_contracts.ErrGrokCatalogAccountMismatch)
		require.Zero(t, repo.casCalls)
		require.Equal(t, "keep", repo.account.Extra["unrelated"])
	})

	t.Run("non positive account id", func(t *testing.T) {
		t.Parallel()
		repo := newGrokCatalogMemoryRepo(grokCatalogPersistAccount())
		got, err := svc_contracts.PersistGrokCatalogObservation(context.Background(), repo, 0, grokCatalogPersistFailure(t, 25))
		require.Nil(t, got)
		require.ErrorIs(t, err, svc_contracts.ErrGrokCatalogAccountMismatch)
		require.Zero(t, repo.getCalls)
	})
}

func TestGrokCatalogPersistKeepsNewerSnapshotWhenObservationIsOlder(t *testing.T) {
	t.Parallel()

	scope := grokCatalogPersistScope(t, 25)
	repo := newGrokCatalogMemoryRepo(&svc_contracts.Account{
		ID:       25,
		Platform: svc_contracts.PlatformGrok,
		Extra: map[string]any{
			"unrelated": "keep",
			svc_contracts.GrokObservedModelsExtraKey: map[string]any{
				"models":             []any{"newer"},
				"fetched_at":         "2026-10-25T05:00:01Z",
				"success_started_at": "2026-10-25T05:00:00Z",
				"last_attempt": map[string]any{
					"started_at":  "2026-10-25T05:00:00Z",
					"finished_at": "2026-10-25T05:00:01Z",
					"status":      "success",
				},
			},
		},
	})

	got, err := svc_contracts.PersistGrokCatalogObservation(context.Background(), repo, 25, grokCatalogPersistSuccess(scope, "2026-10-25T03:00:00Z", "2026-10-25T03:00:01Z", "older"))

	require.NoError(t, err)
	require.Equal(t, []string{"newer"}, got.Models)
	require.Equal(t, "2026-10-25T05:00:01Z", got.FetchedAt)
	require.Zero(t, repo.casCalls)
	require.Zero(t, repo.updateExtraCalls)
	stored, err := repo.GetByID(context.Background(), 25)
	require.NoError(t, err)
	require.Equal(t, []string{"newer"}, svc_contracts.ParseGrokObservedModels(stored.Extra).Models)
	require.Equal(t, "keep", stored.Extra["unrelated"])
}

func TestGrokCatalogPersistCancelStopsImmediately(t *testing.T) {
	t.Parallel()

	t.Run("already canceled", func(t *testing.T) {
		t.Parallel()
		repo := newGrokCatalogMemoryRepo(grokCatalogPersistAccount())
		repo.writesWithoutContextCheck = true
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		got, err := svc_contracts.PersistGrokCatalogObservation(ctx, repo, 25, grokCatalogPersistSuccess(grokCatalogPersistScope(t, 25), "2026-10-25T03:00:00Z", "2026-10-25T03:00:01Z", "grok-4.7"))

		require.Nil(t, got)
		require.ErrorIs(t, err, context.Canceled)
		require.Zero(t, repo.getCalls)
		require.Zero(t, repo.casCalls)
		require.Equal(t, []string{"kept"}, svc_contracts.ParseGrokObservedModels(repo.account.Extra).Models)
	})

	t.Run("canceled between attempts", func(t *testing.T) {
		t.Parallel()
		repo := newGrokCatalogMemoryRepo(grokCatalogPersistAccount())
		repo.writesWithoutContextCheck = true
		repo.conflictsRemaining = 3
		ctx, cancel := context.WithCancel(context.Background())
		repo.afterCAS = func() { cancel() }

		got, err := svc_contracts.PersistGrokCatalogObservation(ctx, repo, 25, grokCatalogPersistSuccess(grokCatalogPersistScope(t, 25), "2026-10-25T03:00:00Z", "2026-10-25T03:00:01Z", "grok-4.7"))

		require.Nil(t, got)
		require.ErrorIs(t, err, context.Canceled)
		require.Equal(t, 1, repo.casCalls)
		require.Equal(t, []string{"kept"}, svc_contracts.ParseGrokObservedModels(repo.account.Extra).Models)
	})
}

func TestGrokCatalogPersistMemoryRepoDeepCopiesAndMergesExtra(t *testing.T) {
	t.Parallel()

	extra := map[string]any{
		"unrelated": "keep",
		svc_contracts.GrokObservedModelsExtraKey: map[string]any{
			"models": []any{"kept"},
		},
	}
	account := &svc_contracts.Account{ID: 25, Platform: svc_contracts.PlatformGrok, Extra: extra, Credentials: map[string]any{"access_token": "token-keep"}}
	repo := newGrokCatalogMemoryRepo(account)
	extra["unrelated"] = "changed-input"
	account.Credentials["access_token"] = "changed-input"

	got, err := repo.GetByID(context.Background(), 25)
	require.NoError(t, err)
	require.Equal(t, "keep", got.Extra["unrelated"])
	got.Extra["unrelated"] = "changed-read"
	got.Extra[svc_contracts.GrokObservedModelsExtraKey].(map[string]any)["models"] = []any{"changed-read"}
	got.Credentials["access_token"] = "changed-read"

	again, err := repo.GetByID(context.Background(), 25)
	require.NoError(t, err)
	require.Equal(t, "keep", again.Extra["unrelated"])
	require.Equal(t, []any{"kept"}, again.Extra[svc_contracts.GrokObservedModelsExtraKey].(map[string]any)["models"])
	require.Equal(t, "token-keep", again.Credentials["access_token"])

	metadata := map[string]any{"source": "manual"}
	require.NoError(t, repo.UpdateExtra(context.Background(), 25, map[string]any{"metadata": metadata}))
	metadata["source"] = "mutated"
	stored, err := repo.GetByID(context.Background(), 25)
	require.NoError(t, err)
	require.Equal(t, "keep", stored.Extra["unrelated"])
	require.Equal(t, "manual", stored.Extra["metadata"].(map[string]any)["source"])
	require.Equal(t, []any{"kept"}, stored.Extra[svc_contracts.GrokObservedModelsExtraKey].(map[string]any)["models"])

	require.NoError(t, repo.UpdateExtra(context.Background(), 25, map[string]any{
		svc_contracts.GrokObservedModelsExtraKey: map[string]any{"models": []any{"replaced"}},
	}))
	stored, err = repo.GetByID(context.Background(), 25)
	require.NoError(t, err)
	require.Equal(t, "keep", stored.Extra["unrelated"])
	require.Equal(t, "manual", stored.Extra["metadata"].(map[string]any)["source"])
	require.Equal(t, []any{"replaced"}, stored.Extra[svc_contracts.GrokObservedModelsExtraKey].(map[string]any)["models"])
	require.ErrorIs(t, repo.UpdateExtra(context.Background(), 99, map[string]any{"metadata": "x"}), svc_contracts.ErrAccountNotFound)
}

func TestGrokCatalogPersistConcurrentWritersAreRaceSafe(t *testing.T) {
	repo := newGrokCatalogMemoryRepo(&svc_contracts.Account{
		ID:          25,
		Platform:    svc_contracts.PlatformGrok,
		Credentials: map[string]any{"access_token": "token-keep"},
		Extra:       map[string]any{"unrelated": "keep"},
	})
	scope := grokCatalogPersistScope(t, 25)
	var wg sync.WaitGroup
	errCh := make(chan error, 3)
	wg.Add(3)
	go func() {
		defer wg.Done()
		_, err := svc_contracts.PersistGrokCatalogObservation(context.Background(), repo, 25, grokCatalogPersistSuccess(scope, "2026-10-25T02:00:00Z", "2026-10-25T02:00:01Z", "older"))
		errCh <- err
	}()
	go func() {
		defer wg.Done()
		_, err := svc_contracts.PersistGrokCatalogObservation(context.Background(), repo, 25, grokCatalogPersistSuccess(scope, "2026-10-25T03:00:00Z", "2026-10-25T03:00:01Z", "newer"))
		errCh <- err
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 50; i++ {
			got, err := repo.GetByID(context.Background(), 25)
			if err != nil {
				errCh <- err
				return
			}
			got.Extra["unrelated"] = "mutated"
			if raw, ok := got.Extra[svc_contracts.GrokObservedModelsExtraKey].(map[string]any); ok {
				raw["models"] = []any{"mutated"}
			}
		}
	}()
	wg.Wait()
	close(errCh)
	for err := range errCh {
		require.NoError(t, err)
	}

	stored, err := repo.GetByID(context.Background(), 25)
	require.NoError(t, err)
	require.Equal(t, "keep", stored.Extra["unrelated"])
	require.Equal(t, "token-keep", stored.Credentials["access_token"])
	require.Equal(t, []string{"newer"}, svc_contracts.ParseGrokObservedModels(stored.Extra).Models)
	require.Zero(t, repo.updateExtraCalls)
}

func grokCatalogPersistScope(t *testing.T, accountID int64) *svc_contracts.GrokCatalogScope {
	t.Helper()
	scope, err := svc_contracts.NewGrokCatalogScope(accountID, svc_contracts.AccountTypeOAuth, "https://cli-chat-proxy.grok.com/v1/models")
	require.NoError(t, err)
	return scope
}

func grokCatalogPersistSuccess(scope *svc_contracts.GrokCatalogScope, started, finished, model string) svc_contracts.GrokCatalogObservation {
	return svc_contracts.GrokCatalogObservation{
		Models: []string{model},
		Attempt: svc_contracts.GrokCatalogAttempt{
			StartedAt:  started,
			FinishedAt: finished,
			Status:     "success",
			Scope:      scope,
		},
	}
}

func grokCatalogPersistFailure(t *testing.T, accountID int64) svc_contracts.GrokCatalogObservation {
	t.Helper()
	return svc_contracts.GrokCatalogObservation{Attempt: svc_contracts.GrokCatalogAttempt{
		StartedAt:  "2026-10-25T03:00:00Z",
		FinishedAt: "2026-10-25T03:00:01Z",
		Status:     "failed",
		ErrorCode:  "transport",
		Scope:      grokCatalogPersistScope(t, accountID),
	}}
}

func grokCatalogPersistAccount() *svc_contracts.Account {
	return &svc_contracts.Account{
		ID:          25,
		Platform:    svc_contracts.PlatformGrok,
		Credentials: map[string]any{"access_token": "token-keep"},
		Extra: map[string]any{
			"unrelated": "keep",
			svc_contracts.GrokObservedModelsExtraKey: map[string]any{
				"models":             []any{"kept"},
				"fetched_at":         "2026-10-25T01:00:01Z",
				"success_started_at": "2026-10-25T01:00:00Z",
				"last_attempt": map[string]any{
					"started_at":  "2026-10-25T01:00:00Z",
					"finished_at": "2026-10-25T01:00:01Z",
					"status":      "failed",
					"error_code":  "transport",
				},
			},
		},
	}
}

type grokCatalogRepoWithoutCAS struct {
	svc_contracts.AccountRepository
	getCalls    int
	updateCalls int
}

func (r *grokCatalogRepoWithoutCAS) GetByID(context.Context, int64) (*svc_contracts.Account, error) {
	r.getCalls++
	return nil, svc_contracts.ErrAccountNotFound
}

func (r *grokCatalogRepoWithoutCAS) UpdateExtra(context.Context, int64, map[string]any) error {
	r.updateCalls++
	return nil
}

type grokCatalogMismatchedIDRepo struct {
	*grokCatalogMemoryRepo
}

func (r *grokCatalogMismatchedIDRepo) GetByID(ctx context.Context, id int64) (*svc_contracts.Account, error) {
	account, err := r.grokCatalogMemoryRepo.GetByID(ctx, id)
	if account != nil {
		account.ID = id + 1
	}
	return account, err
}

// grokCatalogMemoryRepo is the thread-safe account fixture shared with later catalog persistence tests.
type grokCatalogMemoryRepo struct {
	svc_contracts.AccountRepository
	mu                        sync.Mutex
	account                   *svc_contracts.Account
	deleted                   bool
	getCalls                  int
	casCalls                  int
	updateExtraCalls          int
	conflictsRemaining        int
	writesWithoutContextCheck bool
	onConflict                func(*svc_contracts.Account)
	afterCAS                  func()
}

func newGrokCatalogMemoryRepo(account *svc_contracts.Account) *grokCatalogMemoryRepo {
	return &grokCatalogMemoryRepo{account: cloneGrokCatalogMemoryAccount(account)}
}

func (r *grokCatalogMemoryRepo) GetByID(ctx context.Context, id int64) (*svc_contracts.Account, error) {
	if !r.writesWithoutContextCheck {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.getCalls++
	if r.deleted || r.account == nil || r.account.ID != id {
		return nil, svc_contracts.ErrAccountNotFound
	}
	return cloneGrokCatalogMemoryAccount(r.account), nil
}

func (r *grokCatalogMemoryRepo) UpdateExtra(ctx context.Context, id int64, updates map[string]any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.updateExtraCalls++
	if r.deleted || r.account == nil || r.account.ID != id {
		return svc_contracts.ErrAccountNotFound
	}
	if r.account.Extra == nil {
		r.account.Extra = map[string]any{}
	}
	for key, value := range updates {
		r.account.Extra[key] = cloneGrokCatalogMemoryValue(value)
	}
	return nil
}

func (r *grokCatalogMemoryRepo) CompareAndSwapGrokObservedModels(ctx context.Context, id int64, expected, next json.RawMessage) (bool, error) {
	if !r.writesWithoutContextCheck {
		if err := ctx.Err(); err != nil {
			return false, err
		}
	}
	expectedJSON, err := normalizeGrokCatalogMemoryJSON(expected)
	if err != nil {
		return false, err
	}
	nextJSON, err := normalizeGrokCatalogMemoryJSON(next)
	if err != nil {
		return false, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.casCalls++
	if r.conflictsRemaining > 0 {
		r.conflictsRemaining--
		if r.onConflict != nil {
			r.onConflict(r.account)
		}
		if r.afterCAS != nil {
			r.afterCAS()
		}
		return false, nil
	}
	if r.deleted || r.account == nil || r.account.ID != id || r.account.Platform != svc_contracts.PlatformGrok {
		if r.afterCAS != nil {
			r.afterCAS()
		}
		return false, nil
	}
	current, err := grokCatalogMemoryCurrentJSON(r.account)
	if err != nil {
		return false, err
	}
	if !grokCatalogMemoryJSONEqual(current, expectedJSON) {
		if r.afterCAS != nil {
			r.afterCAS()
		}
		return false, nil
	}
	var decoded any
	if err := json.Unmarshal(nextJSON, &decoded); err != nil {
		return false, err
	}
	if r.account.Extra == nil {
		r.account.Extra = map[string]any{}
	}
	r.account.Extra[svc_contracts.GrokObservedModelsExtraKey] = cloneGrokCatalogMemoryValue(decoded)
	if r.afterCAS != nil {
		r.afterCAS()
	}
	return true, nil
}

func grokCatalogMemoryCurrentJSON(account *svc_contracts.Account) (json.RawMessage, error) {
	var current any
	if account != nil && account.Extra != nil {
		current = account.Extra[svc_contracts.GrokObservedModelsExtraKey]
	}
	raw, err := json.Marshal(current)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

func normalizeGrokCatalogMemoryJSON(raw json.RawMessage) (json.RawMessage, error) {
	if len(bytesTrimSpace(raw)) == 0 {
		return json.RawMessage("null"), nil
	}
	if !json.Valid(raw) {
		return nil, errGrokCatalogMemoryInvalidJSON
	}
	return raw, nil
}

func grokCatalogMemoryJSONEqual(left, right json.RawMessage) bool {
	var lhs, rhs any
	if err := json.Unmarshal(left, &lhs); err != nil {
		return false
	}
	if err := json.Unmarshal(right, &rhs); err != nil {
		return false
	}
	return reflect.DeepEqual(lhs, rhs)
}

func cloneGrokCatalogMemoryAccount(account *svc_contracts.Account) *svc_contracts.Account {
	if account == nil {
		return nil
	}
	cloned := *account
	cloned.Extra = cloneGrokCatalogMemoryMap(account.Extra)
	cloned.Credentials = cloneGrokCatalogMemoryMap(account.Credentials)
	if account.GroupIDs != nil {
		cloned.GroupIDs = append([]int64(nil), account.GroupIDs...)
	}
	if account.RateMultiplier != nil {
		value := *account.RateMultiplier
		cloned.RateMultiplier = &value
	}
	return &cloned
}

func cloneGrokCatalogMemoryMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	cloned, ok := cloneGrokCatalogMemoryValue(in).(map[string]any)
	if !ok {
		return map[string]any{}
	}
	return cloned
}

func cloneGrokCatalogMemoryValue(value any) any {
	raw, err := json.Marshal(value)
	if err != nil {
		panic("grok catalog memory value must be json: " + err.Error())
	}
	var cloned any
	if err := json.Unmarshal(raw, &cloned); err != nil {
		panic("grok catalog memory value must be json: " + err.Error())
	}
	return cloned
}

func bytesTrimSpace(raw []byte) []byte {
	start, end := 0, len(raw)
	for start < end && isASCIISpace(raw[start]) {
		start++
	}
	for end > start && isASCIISpace(raw[end-1]) {
		end--
	}
	return raw[start:end]
}

func isASCIISpace(b byte) bool {
	return b == ' ' || b == '\n' || b == '\t' || b == '\r'
}
