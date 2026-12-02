package gateway

import (
	context "context"

	errors "errors"
	fmt "fmt"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	gin "github.com/gin-gonic/gin"
	slog "log/slog"
	http "net/http"
	strings "strings"
	time "time"
)

const (
	GrokCredentialFailoverDeadlineKey = "grok_credential_failover_deadline"
	grokCredentialFailoverBudget      = 15 * time.Second
	grokCredentialMutationTimeout     = 5 * time.Second
	grokCredentialMutationConfirmWait = 250 * time.Millisecond
	grokCredentialCacheCleanupTimeout = 500 * time.Millisecond

	GrokCredentialUnavailableClientMessage = "No healthy Grok OAuth account is currently available"

	GrokCredentialReasonRevoked          GatewayFailureReason = "grok_oauth_credential_revoked"
	GrokCredentialReasonMissing          GatewayFailureReason = "grok_oauth_credentials_missing"
	GrokCredentialReasonEntitlement      GatewayFailureReason = "grok_oauth_entitlement_action_required"
	GrokCredentialReasonProxyInvalid     GatewayFailureReason = "grok_oauth_proxy_invalid"
	GrokCredentialReasonRefreshTransient GatewayFailureReason = "grok_oauth_refresh_transient"
	GrokCredentialReasonProviderConfig   GatewayFailureReason = "grok_oauth_provider_config"
	GrokCredentialReasonProviderDown     GatewayFailureReason = "grok_oauth_provider_unavailable"
	GrokCredentialReasonAccountChanged   GatewayFailureReason = "grok_oauth_account_state_changed"
	GrokCredentialReasonStateUpdate      GatewayFailureReason = "grok_oauth_account_state_update_failed"
	GrokCredentialReasonFailoverTimeout  GatewayFailureReason = "grok_oauth_failover_timeout"
)

var ErrGrokCredentialStateUpdateFailed = errors.New("grok oauth account state update failed")

type GrokCredentialFailureClass struct {
	InternalScope   GatewayFailureScope  `json:"-" yaml:"-" xml:"-"`
	InternalReason  GatewayFailureReason `json:"-" yaml:"-" xml:"-"`
	InternalAction  NextAccountAction    `json:"-" yaml:"-" xml:"-"`
	Permanent       bool                 `json:"-" yaml:"-" xml:"-"`
	Transient       bool                 `json:"-" yaml:"-" xml:"-"`
	InternalMessage string               `json:"-" yaml:"-" xml:"-"`
	snapshot        *svc_contracts.GrokCredentialMutationSnapshot
}

func grokCredentialFailureSnapshot(err error) (svc_contracts.GrokCredentialMutationSnapshot, bool) {
	var snapshotErr *svc_contracts.GrokCredentialFailureSnapshotError
	if !errors.As(err, &snapshotErr) || snapshotErr == nil {
		return svc_contracts.GrokCredentialMutationSnapshot{}, false
	}
	return snapshotErr.InternalSnapshot, true
}

type GrokCredentialConditionalStateRepository interface {
	SetGrokCredentialErrorIfMatch(context.Context, int64, svc_contracts.GrokCredentialMutationSnapshot, string) (bool, error)
	SetGrokCredentialTempUnschedulableIfMatch(context.Context, int64, svc_contracts.GrokCredentialMutationSnapshot, time.Time, string) (bool, error)
}

// GetRequestCredential applies the request-path credential and failover contract
// before any upstream transport is opened.
func (s *OpenAIGatewayService) GetRequestCredential(ctx context.Context, c *gin.Context, account *svc_contracts.Account) (string, string, error) {
	return s.InternalGetRequestCredential(ctx, c, account)
}

func (s *OpenAIGatewayService) InternalGetRequestCredential(ctx context.Context, c *gin.Context, account *svc_contracts.Account) (string, string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if account == nil {
		return "", "", errors.New("account is nil")
	}
	if !account.IsGrokOAuth() {
		return s.GetAccessToken(ctx, account)
	}
	if err := ctx.Err(); err != nil {
		return "", "", err
	}
	if s == nil || s.InternalGrokTokenProvider == nil {
		return "", "", s.NewGrokCredentialFailover(c, account, GrokCredentialFailureClass{
			InternalScope:   GatewayFailureScopeProvider,
			InternalReason:  GrokCredentialReasonProviderConfig,
			InternalAction:  NextAccountStop,
			InternalMessage: "Grok OAuth credential provider is unavailable",
		})
	}
	if s.IsOpenAIAccountRuntimeBlocked(account) {
		return "", "", s.NewGrokCredentialFailover(c, account, GrokCredentialFailureClass{
			InternalScope:   GatewayFailureScopeAccount,
			InternalReason:  GrokCredentialReasonAccountChanged,
			InternalAction:  NextAccountRetry,
			InternalMessage: "Grok OAuth account is not currently schedulable",
		})
	}

	credentialCtx, cancel, budgetExpired := grokCredentialAcquisitionContext(ctx, c)
	if cancel != nil {
		defer cancel()
	}
	if budgetExpired {
		return "", "", s.NewGrokCredentialFailover(c, account, GrokCredentialFailureClass{
			InternalScope:   GatewayFailureScopeRequest,
			InternalReason:  GrokCredentialReasonFailoverTimeout,
			InternalAction:  NextAccountStop,
			InternalMessage: "Grok OAuth credential failover budget exhausted",
		})
	}

	token, kind, err := s.GetAccessToken(credentialCtx, account)
	if err == nil {
		if s.IsOpenAIAccountRuntimeBlocked(account) {
			return "", "", s.NewGrokCredentialFailover(c, account, GrokCredentialFailureClass{
				InternalScope:   GatewayFailureScopeAccount,
				InternalReason:  GrokCredentialReasonAccountChanged,
				InternalAction:  NextAccountRetry,
				InternalMessage: "Grok OAuth account is not currently schedulable",
			})
		}
		return token, kind, nil
	}
	if parentErr := ctx.Err(); parentErr != nil {
		return "", "", parentErr
	}
	if credentialCtx.Err() != nil {
		return "", "", s.NewGrokCredentialFailover(c, account, GrokCredentialFailureClass{
			InternalScope:   GatewayFailureScopeRequest,
			InternalReason:  GrokCredentialReasonFailoverTimeout,
			InternalAction:  NextAccountStop,
			InternalMessage: "Grok OAuth credential failover budget exhausted",
		})
	}

	class := ClassifyGrokCredentialFailure(account, err)
	if snapshot, ok := grokCredentialFailureSnapshot(err); ok {
		class.snapshot = &snapshot
	}
	if ctx.Err() != nil {
		return "", "", ctx.Err()
	}
	if class.Permanent || class.Transient {
		freshToken, mutationErr := s.ApplyGrokCredentialAccountFailure(credentialCtx, account, class)
		if freshToken != "" {
			return freshToken, "oauth", nil
		}
		if mutationErr != nil {
			if ctx.Err() != nil {
				return "", "", ctx.Err()
			}
			if credentialCtx.Err() != nil {
				return "", "", s.NewGrokCredentialFailover(c, account, GrokCredentialFailureClass{
					InternalScope:   GatewayFailureScopeRequest,
					InternalReason:  GrokCredentialReasonFailoverTimeout,
					InternalAction:  NextAccountStop,
					InternalMessage: "Grok OAuth credential failover budget exhausted",
				})
			}
			if errors.Is(mutationErr, svc_contracts.ErrOAuthRefreshAccountStateChanged) {
				class = GrokCredentialFailureClass{
					InternalScope:   GatewayFailureScopeAccount,
					InternalReason:  GrokCredentialReasonAccountChanged,
					InternalAction:  NextAccountRetry,
					InternalMessage: "Grok OAuth account eligibility changed",
				}
			} else if errors.Is(mutationErr, svc_contracts.ErrOAuthRefreshAccountRereadFailed) {
				class = GrokCredentialFailureClass{
					InternalScope:   GatewayFailureScopeProvider,
					InternalReason:  GrokCredentialReasonProviderDown,
					InternalAction:  NextAccountStop,
					InternalMessage: "Grok OAuth account state is temporarily unavailable",
				}
			} else {
				class = GrokCredentialFailureClass{
					InternalScope:   GatewayFailureScopeProvider,
					InternalReason:  GrokCredentialReasonStateUpdate,
					InternalAction:  NextAccountStop,
					InternalMessage: "Grok OAuth account state could not be updated safely",
				}
			}
		}
	}
	return "", "", s.NewGrokCredentialFailover(c, account, class)
}

func grokCredentialAcquisitionContext(ctx context.Context, c *gin.Context) (context.Context, context.CancelFunc, bool) {
	if c == nil {
		return ctx, nil, false
	}
	deadline := time.Time{}
	if raw, ok := c.Get(GrokCredentialFailoverDeadlineKey); ok {
		deadline, _ = raw.(time.Time)
	}
	if deadline.IsZero() {
		deadline = time.Now().Add(grokCredentialFailoverBudget)
		c.Set(GrokCredentialFailoverDeadlineKey, deadline)
	}
	if !time.Now().Before(deadline) {
		return ctx, nil, true
	}
	acquireCtx, cancel := context.WithDeadline(ctx, deadline)
	return acquireCtx, cancel, false
}

func ClassifyGrokCredentialFailure(account *svc_contracts.Account, err error) GrokCredentialFailureClass {
	stableReason := strings.ToLower(strings.TrimSpace(infraerrors.Reason(err)))
	message := ""
	if err != nil {
		message = strings.ToLower(err.Error())
	}
	contains := func(values ...string) bool {
		for _, value := range values {
			if strings.Contains(stableReason, value) || strings.Contains(message, value) {
				return true
			}
		}
		return false
	}
	var providerConfigErr *svc_contracts.ProviderConfigurationRefreshError
	var containmentErr *svc_contracts.ProviderCycleContainmentRefreshError

	switch {
	case errors.Is(err, svc_contracts.ErrGrokOAuthRefreshTokenMissing), errors.Is(err, svc_contracts.ErrGrokOAuthAccessTokenMissing), errors.Is(err, svc_contracts.ErrGrokOAuthAccessTokenExpired):
		return GrokCredentialFailureClass{InternalScope: GatewayFailureScopeAccount, InternalReason: GrokCredentialReasonMissing, InternalAction: NextAccountRetry, Permanent: true, InternalMessage: "Grok OAuth credentials are missing or expired"}
	case contains("invalid_grant", "invalid_refresh_token", "token_expired", "refresh_token_reused", "refresh_token_invalidated", "app_session_terminated"):
		return GrokCredentialFailureClass{InternalScope: GatewayFailureScopeAccount, InternalReason: GrokCredentialReasonRevoked, InternalAction: NextAccountRetry, Permanent: true, InternalMessage: "Grok OAuth credentials require account action"}
	case contains("spending limit", "run out of credits", "out of credits", "credits exhausted", "included free usage"):
		// Billing and rolling free-usage exhaustion recover without replacing the
		// OAuth credential. Treat refresh failures as transient so the account
		// remains eligible for a later quota probe.
		return GrokCredentialFailureClass{InternalScope: GatewayFailureScopeAccount, InternalReason: GrokCredentialReasonRefreshTransient, InternalAction: NextAccountRetry, Transient: true, InternalMessage: "Grok OAuth billing quota is temporarily exhausted"}
	case contains("grok_oauth_entitlement_denied", "entitlement_denied", "access_denied", "subscription required", "no active grok subscription"):
		return GrokCredentialFailureClass{InternalScope: GatewayFailureScopeAccount, InternalReason: GrokCredentialReasonEntitlement, InternalAction: NextAccountRetry, Permanent: true, InternalMessage: "Grok OAuth entitlement requires account action"}
	case errors.Is(err, svc_contracts.ErrGrokOAuthConfiguredProxyMiss), contains("grok_oauth_proxy_not_found"):
		return GrokCredentialFailureClass{InternalScope: GatewayFailureScopeAccount, InternalReason: GrokCredentialReasonProxyInvalid, InternalAction: NextAccountRetry, Permanent: true, InternalMessage: "Grok OAuth account proxy configuration is invalid"}
	case errors.Is(err, svc_contracts.ErrOAuthRefreshAccountRereadFailed):
		return GrokCredentialFailureClass{InternalScope: GatewayFailureScopeProvider, InternalReason: GrokCredentialReasonProviderDown, InternalAction: NextAccountStop, InternalMessage: "Grok OAuth account state is temporarily unavailable"}
	case errors.Is(err, svc_contracts.ErrOAuthRefreshCredentialPersist):
		return GrokCredentialFailureClass{InternalScope: GatewayFailureScopeProvider, InternalReason: GrokCredentialReasonProviderDown, InternalAction: NextAccountStop, InternalMessage: "Grok OAuth shared credential state is temporarily unavailable"}
	case errors.As(err, &containmentErr):
		return GrokCredentialFailureClass{InternalScope: GatewayFailureScopeProvider, InternalReason: GrokCredentialReasonProviderDown, InternalAction: NextAccountStop, InternalMessage: "Grok OAuth provider state is temporarily unavailable"}
	case errors.Is(err, svc_contracts.ErrOAuthRefreshAccountStateChanged):
		return GrokCredentialFailureClass{InternalScope: GatewayFailureScopeAccount, InternalReason: GrokCredentialReasonAccountChanged, InternalAction: NextAccountRetry, InternalMessage: "Grok OAuth account eligibility changed"}
	case errors.As(err, &providerConfigErr):
		return GrokCredentialFailureClass{InternalScope: GatewayFailureScopeProvider, InternalReason: GrokCredentialReasonProviderConfig, InternalAction: NextAccountStop, InternalMessage: "Grok OAuth provider configuration is unavailable"}
	case errors.Is(err, svc_contracts.ErrGrokOAuthRefreshNotConfigured), contains("invalid_client", "unauthorized_client", "invalid_scope", "unknown scope", "grok oauth service is not configured", "grok_oauth_proxy_not_available"):
		return GrokCredentialFailureClass{InternalScope: GatewayFailureScopeProvider, InternalReason: GrokCredentialReasonProviderConfig, InternalAction: NextAccountStop, InternalMessage: "Grok OAuth provider configuration is unavailable"}
	case contains("grok_oauth_proxy_lookup_failed"),
		contains("grok_oauth_token_refresh_failed") && contains("status 403") && (account == nil || account.ProxyID == nil):
		return GrokCredentialFailureClass{InternalScope: GatewayFailureScopeProvider, InternalReason: GrokCredentialReasonProviderDown, InternalAction: NextAccountStop, InternalMessage: "Grok OAuth provider is temporarily unavailable"}
	case contains("grok_oauth_client_init_failed") && (account == nil || account.ProxyID == nil):
		return GrokCredentialFailureClass{InternalScope: GatewayFailureScopeProvider, InternalReason: GrokCredentialReasonProviderConfig, InternalAction: NextAccountStop, InternalMessage: "Grok OAuth provider configuration is unavailable"}
	case contains("grok_oauth_request_failed") && (account == nil || account.ProxyID == nil):
		return GrokCredentialFailureClass{InternalScope: GatewayFailureScopeProvider, InternalReason: GrokCredentialReasonProviderDown, InternalAction: NextAccountStop, InternalMessage: "Grok OAuth provider is temporarily unavailable"}
	case contains("status 429", "status 500", "status 502", "status 503", "status 504") && (account == nil || account.ProxyID == nil):
		return GrokCredentialFailureClass{InternalScope: GatewayFailureScopeProvider, InternalReason: GrokCredentialReasonProviderDown, InternalAction: NextAccountStop, InternalMessage: "Grok OAuth provider is temporarily unavailable"}
	default:
		return GrokCredentialFailureClass{InternalScope: GatewayFailureScopeAccount, InternalReason: GrokCredentialReasonRefreshTransient, InternalAction: NextAccountRetry, Transient: true, InternalMessage: "Grok OAuth credential refresh is temporarily unavailable"}
	}
}

func (s *OpenAIGatewayService) ApplyGrokCredentialAccountFailure(ctx context.Context, account *svc_contracts.Account, class GrokCredentialFailureClass) (string, error) {
	if s == nil || account == nil || ctx == nil || ctx.Err() != nil {
		if ctx != nil {
			return "", ctx.Err()
		}
		return "", context.Canceled
	}
	mutationMu := s.GrokCredentialMutationLock(account.ID)
	if err := mutationMu.Lock(ctx); err != nil {
		return "", err
	}
	defer mutationMu.Unlock()
	stateRepo, hasConditionalStateRepo := s.InternalAccountRepo.(GrokCredentialConditionalStateRepository)
	snapshot := svc_contracts.InternalGrokCredentialMutationSnapshot(account)
	if class.snapshot != nil {
		snapshot = *class.snapshot
	}
	if token, err := s.validateCurrentGrokCredentialFailure(ctx, account.ID, snapshot, class); err != nil || token != "" {
		return token, err
	}

	if class.Permanent {
		if token, ok := s.grokCredentialConcurrentlyRefreshedToken(ctx, account.ID, snapshot); ok {
			return token, nil
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		rollbackRuntime := s.BlockGrokCredentialRuntime(account, time.Time{}, string(class.InternalReason))
		keepRuntimeBlock := false
		runtimeRollbackDone := false
		defer func() {
			if !keepRuntimeBlock && !runtimeRollbackDone {
				rollbackRuntime()
			}
		}()
		if s.InternalAccountRepo == nil {
			keepRuntimeBlock = true
			return "", fmt.Errorf("%w: account repository is not configured", ErrGrokCredentialStateUpdateFailed)
		}
		if !hasConditionalStateRepo {
			keepRuntimeBlock = true
			return "", fmt.Errorf("%w: conditional account repository is not configured", ErrGrokCredentialStateUpdateFailed)
		}
		stateCtx, cancel := context.WithTimeout(ctx, grokCredentialMutationTimeout)
		if err := ctx.Err(); err != nil {
			cancel()
			return "", err
		}
		updated, err := stateRepo.SetGrokCredentialErrorIfMatch(stateCtx, account.ID, snapshot, string(class.InternalReason))
		requestErr := ctx.Err()
		cancel()
		if err != nil {
			slog.Warn("grok_credential_failure.set_error_failed", "account_id", account.ID, "reason", class.InternalReason, "error", err)
			if requestErr != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				if s.grokCredentialMutationCommitted(account.ID, class, time.Time{}) {
					updated = true
				} else if requestErr != nil {
					return "", requestErr
				} else {
					keepRuntimeBlock = true
					return "", fmt.Errorf("%w: permanent state commit could not be confirmed: %v", ErrGrokCredentialStateUpdateFailed, err)
				}
			} else {
				keepRuntimeBlock = true
				return "", fmt.Errorf("%w: persist permanent state: %v", ErrGrokCredentialStateUpdateFailed, err)
			}
		}
		if !updated {
			rollbackRuntime()
			runtimeRollbackDone = true
			return s.resolveGrokCredentialCASMiss(ctx, account.ID, snapshot)
		}
		// SetError is the linearization point: the durable quarantine is now
		// committed and this node's runtime block must not be rolled back.
		keepRuntimeBlock = true
		if s.InternalGrokTokenProvider == nil {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			return "", fmt.Errorf("%w: token provider is not configured", ErrGrokCredentialStateUpdateFailed)
		}
		invalidateCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), grokCredentialCacheCleanupTimeout)
		err = s.InternalGrokTokenProvider.InvalidateToken(invalidateCtx, account)
		cancel()
		if err != nil {
			slog.Warn("grok_credential_failure.invalidate_token_failed", "account_id", account.ID, "reason", class.InternalReason, "error", err)
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			return "", fmt.Errorf("%w: invalidate cached credential: %v", ErrGrokCredentialStateUpdateFailed, err)
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", nil
	}

	if class.Transient {
		until := time.Now().Add(svc_contracts.TokenRefreshTempUnschedDuration)
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		rollbackRuntime := s.BlockGrokCredentialRuntime(account, until, string(class.InternalReason))
		keepRuntimeBlock := false
		runtimeRollbackDone := false
		defer func() {
			if !keepRuntimeBlock && !runtimeRollbackDone {
				rollbackRuntime()
			}
		}()
		stateCtx, cancel := context.WithTimeout(ctx, grokCredentialMutationTimeout)
		if s.InternalAccountRepo == nil {
			cancel()
			keepRuntimeBlock = true
			return "", fmt.Errorf("%w: account repository is not configured", ErrGrokCredentialStateUpdateFailed)
		}
		if !hasConditionalStateRepo {
			cancel()
			keepRuntimeBlock = true
			return "", fmt.Errorf("%w: conditional account repository is not configured", ErrGrokCredentialStateUpdateFailed)
		}
		if err := ctx.Err(); err != nil {
			cancel()
			return "", err
		}
		updated, err := stateRepo.SetGrokCredentialTempUnschedulableIfMatch(stateCtx, account.ID, snapshot, until, string(class.InternalReason))
		requestErr := ctx.Err()
		cancel()
		if err != nil {
			slog.Warn("grok_credential_failure.set_temp_unschedulable_failed", "account_id", account.ID, "reason", class.InternalReason, "error", err)
			if requestErr != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				if s.grokCredentialMutationCommitted(account.ID, class, until) {
					updated = true
				} else if requestErr != nil {
					return "", requestErr
				} else {
					keepRuntimeBlock = true
					return "", fmt.Errorf("%w: transient state commit could not be confirmed: %v", ErrGrokCredentialStateUpdateFailed, err)
				}
			} else {
				keepRuntimeBlock = true
				return "", fmt.Errorf("%w: persist transient state: %v", ErrGrokCredentialStateUpdateFailed, err)
			}
		}
		if !updated {
			rollbackRuntime()
			runtimeRollbackDone = true
			return s.resolveGrokCredentialCASMiss(ctx, account.ID, snapshot)
		}
		// The temporary quarantine is durable after SetTempUnschedulable succeeds.
		keepRuntimeBlock = true
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", nil
	}

	return "", nil
}

func (s *OpenAIGatewayService) validateCurrentGrokCredentialFailure(
	ctx context.Context,
	accountID int64,
	snapshot svc_contracts.GrokCredentialMutationSnapshot,
	class GrokCredentialFailureClass,
) (string, error) {
	if s == nil || s.InternalAccountRepo == nil || accountID <= 0 || ctx == nil || ctx.Err() != nil {
		if ctx != nil {
			return "", ctx.Err()
		}
		return "", context.Canceled
	}
	checkCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	latest, err := s.InternalAccountRepo.GetByID(checkCtx, accountID)
	if err != nil {
		if errors.Is(err, svc_contracts.ErrAccountNotFound) {
			return "", svc_contracts.ErrOAuthRefreshAccountStateChanged
		}
		return "", fmt.Errorf("%w: %v", svc_contracts.ErrOAuthRefreshAccountRereadFailed, err)
	}
	if latest == nil || !latest.IsGrokOAuth() || !latest.IsSchedulable() || s.IsOpenAIAccountRuntimeBlocked(latest) {
		return "", svc_contracts.ErrOAuthRefreshAccountStateChanged
	}
	latestSnapshot := svc_contracts.InternalGrokCredentialMutationSnapshot(latest)
	if latestSnapshot.CredentialsJSON != snapshot.CredentialsJSON ||
		!svc_contracts.GrokCredentialProxyIDsEqual(latestSnapshot.ProxyID, snapshot.ProxyID) {
		if token, ok := s.grokCredentialConcurrentlyRefreshedToken(ctx, accountID, snapshot); ok {
			return token, nil
		}
		return "", svc_contracts.ErrOAuthRefreshAccountStateChanged
	}

	// A configured proxy is external to the account-row CAS identity. Recheck
	// the hydrated proxy object so restoring a deleted row under the same ID
	// wins over a stale proxy-invalid failure.
	if class.InternalReason == GrokCredentialReasonProxyInvalid {
		if latest.ProxyID == nil || latest.Proxy != nil {
			return "", svc_contracts.ErrOAuthRefreshAccountStateChanged
		}
	} else if latest.ProxyID != nil && latest.Proxy == nil {
		return "", svc_contracts.ErrOAuthRefreshAccountStateChanged
	}

	if class.InternalReason == GrokCredentialReasonMissing {
		expiresAt := latest.GetCredentialAsTime("expires_at")
		credentialsStillMissing := strings.TrimSpace(latest.GetGrokAccessToken()) == "" ||
			strings.TrimSpace(latest.GetGrokRefreshToken()) == "" || expiresAt == nil || !time.Now().Before(*expiresAt)
		if !credentialsStillMissing {
			return "", svc_contracts.ErrOAuthRefreshAccountStateChanged
		}
	}
	return "", nil
}

func (s *OpenAIGatewayService) GrokCredentialMutationLock(accountID int64) *OauthRefreshLocalLock {
	actual, _ := s.grokCredentialMutationLocks.LoadOrStore(accountID, newOAuthRefreshLocalLock())
	mu, ok := actual.(*OauthRefreshLocalLock)
	if !ok {
		mu = newOAuthRefreshLocalLock()
		s.grokCredentialMutationLocks.Store(accountID, mu)
	}
	return mu
}

func (s *OpenAIGatewayService) grokCredentialMutationCommitted(accountID int64, class GrokCredentialFailureClass, until time.Time) bool {
	if s == nil || s.InternalAccountRepo == nil || accountID <= 0 {
		return false
	}
	confirmCtx, cancel := context.WithTimeout(context.Background(), grokCredentialMutationConfirmWait)
	defer cancel()
	latest, err := s.InternalAccountRepo.GetByID(confirmCtx, accountID)
	if err != nil || latest == nil {
		return false
	}
	if class.Permanent {
		return latest.Status == svc_contracts.StatusError && !latest.Schedulable && latest.ErrorMessage == string(class.InternalReason)
	}
	if class.Transient {
		return latest.TempUnschedulableUntil != nil && !latest.TempUnschedulableUntil.Before(until) &&
			latest.TempUnschedulableReason == string(class.InternalReason)
	}
	return false
}

func (s *OpenAIGatewayService) resolveGrokCredentialCASMiss(ctx context.Context, accountID int64, snapshot svc_contracts.GrokCredentialMutationSnapshot) (string, error) {
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if token, ok := s.grokCredentialConcurrentlyRefreshedToken(ctx, accountID, snapshot); ok {
		return token, nil
	}
	return "", svc_contracts.ErrOAuthRefreshAccountStateChanged
}

func (s *OpenAIGatewayService) BlockGrokCredentialRuntime(account *svc_contracts.Account, until time.Time, reason string) func() {
	if s == nil || account == nil {
		return func() {}
	}
	mu := s.openAIAccountRuntimeBlockLock(account.ID)
	mu.Lock()
	before, hadBefore := s.OpenaiAccountRuntimeBlockUntil.Load(account.ID)
	installedGeneration, changed := s.blockAccountSchedulingLocked(account, until, reason)
	installed, installedOK := s.OpenaiAccountRuntimeBlockUntil.Load(account.ID)
	installedUntil, isTime := installed.(time.Time)
	mu.Unlock()
	if !changed || !installedOK || !isTime {
		return func() {}
	}
	if hadBefore {
		if beforeUntil, ok := before.(time.Time); ok && beforeUntil.Equal(installedUntil) {
			return func() {}
		}
	}
	return func() {
		mu.Lock()
		defer mu.Unlock()
		generation, ok := s.openaiAccountRuntimeBlockGeneration.Load(account.ID)
		if !ok || generation != installedGeneration {
			return
		}
		current, ok := s.OpenaiAccountRuntimeBlockUntil.Load(account.ID)
		currentUntil, isTime := current.(time.Time)
		if !ok || !isTime || !currentUntil.Equal(installedUntil) {
			return
		}
		if hadBefore {
			s.OpenaiAccountRuntimeBlockUntil.Store(account.ID, before)
			s.openaiAccountRuntimeBlockGeneration.Store(account.ID, s.openaiAccountRuntimeBlockSequence.Add(1))
			return
		}
		s.OpenaiAccountRuntimeBlockUntil.Delete(account.ID)
		s.openaiAccountRuntimeBlockGeneration.Store(account.ID, s.openaiAccountRuntimeBlockSequence.Add(1))
	}
}

func (s *OpenAIGatewayService) grokCredentialConcurrentlyRefreshedToken(ctx context.Context, accountID int64, baseline svc_contracts.GrokCredentialMutationSnapshot) (string, bool) {
	if s == nil || s.InternalAccountRepo == nil || accountID <= 0 || ctx == nil || ctx.Err() != nil {
		return "", false
	}
	checkCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	latest, err := s.InternalAccountRepo.GetByID(checkCtx, accountID)
	if err != nil || latest == nil {
		return "", false
	}
	latestSnapshot := svc_contracts.InternalGrokCredentialMutationSnapshot(latest)
	if !svc_contracts.GrokCredentialProxyIDsEqual(latestSnapshot.ProxyID, baseline.ProxyID) ||
		latestSnapshot.CredentialsJSON == baseline.CredentialsJSON || !latest.IsSchedulable() ||
		(latest.ProxyID != nil && latest.Proxy == nil) || s.IsOpenAIAccountRuntimeBlocked(latest) {
		return "", false
	}
	latestToken := strings.TrimSpace(latest.GetGrokAccessToken())
	if latestToken == "" || strings.TrimSpace(latest.GetGrokRefreshToken()) == "" {
		return "", false
	}
	expiresAt := latest.GetCredentialAsTime("expires_at")
	if expiresAt == nil || !time.Now().Before(*expiresAt) {
		return "", false
	}
	return latestToken, true
}

func (s *OpenAIGatewayService) NewGrokCredentialFailover(c *gin.Context, account *svc_contracts.Account, class GrokCredentialFailureClass) error {
	if strings.TrimSpace(class.InternalMessage) == "" {
		class.InternalMessage = "Grok OAuth credentials are unavailable"
	}
	AppendOpsUpstreamError(c, svc_contracts.OpsUpstreamErrorEvent{
		// Credential acquisition happens before the inference transport opens,
		// so the account binding is not evidence of an inference proxy route.
		ProxyID:   nil,
		ProxyName: OpsProxyNameUnknown,
		Platform:  svc_contracts.PlatformGrok,
		AccountID: account.ID,
		Stage:     string(GatewayFailureStageAccountAuth),
		Scope:     string(class.InternalScope),
		Reason:    string(class.InternalReason),
		Kind:      "credential_failover",
		Message:   class.InternalMessage,
	})
	return &UpstreamFailoverError{
		Stage:             GatewayFailureStageAccountAuth,
		Scope:             class.InternalScope,
		Reason:            class.InternalReason,
		NextAccountAction: class.InternalAction,
		ClientStatusCode:  http.StatusServiceUnavailable,
		ClientMessage:     GrokCredentialUnavailableClientMessage,
	}
}
