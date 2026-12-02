package gateway

import (
	context "context"

	errors "errors"

	http "net/http"
	strings "strings"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

type AgentIdentityTaskRecoveredError struct{}

func (e *AgentIdentityTaskRecoveredError) Error() string {
	return "agent identity task recovered"
}

// ValidateOpenAIAgentIdentityPrivateKey validates the stored PKCS#8 Ed25519
// form without returning or logging the key material.
func ValidateOpenAIAgentIdentityPrivateKey(encoded string) error {
	account := &svc_contracts.Account{Credentials: map[string]any{"agent_private_key": encoded}}
	_, err := svc_contracts.AgentIdentityPrivateKey(account)
	return err
}

func (s *OpenAIGatewayService) EnsureAgentIdentityTask(ctx context.Context, account *svc_contracts.Account, expectedTaskID string) error {
	if s == nil {
		return errors.New("openai gateway service is nil")
	}
	return svc_contracts.EnsureAgentIdentityTaskForAccount(ctx, s.InternalAccountRepo, s, &s.agentIdentityTaskMu, account, expectedTaskID)
}

func IsAgentIdentityTaskInvalidWSDialError(err *OpenAIWSDialError) bool {
	return err != nil && svc_contracts.IsAgentIdentityTaskInvalidHTTPResponse(err.StatusCode, err.ResponseBody)
}

func (s *OpenAIGatewayService) BuildOpenAIAuthenticationHeaders(ctx context.Context, account *svc_contracts.Account, token string) (http.Header, error) {
	if account == nil {
		return nil, errors.New("account is nil")
	}
	credAccount := account
	if account.IsShadow() {
		resolved, err := svc_contracts.ResolveCredentialAccount(ctx, s.InternalAccountRepo, account)
		if err != nil {
			return nil, err
		}
		credAccount = resolved
	}
	headers := make(http.Header)
	if credAccount != nil && credAccount.IsOpenAIAgentIdentity() {
		agentHeaders, err := svc_contracts.BuildAgentIdentityAuthenticationHeaders(ctx, s.InternalAccountRepo, s, &s.agentIdentityTaskMu, credAccount)
		if err != nil {
			return nil, err
		}
		return agentHeaders, nil
	}
	headers.Set("Authorization", "Bearer "+token)
	return headers, nil
}

func (s *OpenAIGatewayService) refreshOpenAIAgentIdentityHeaders(ctx context.Context, account *svc_contracts.Account, headers http.Header) (http.Header, error) {
	if account == nil {
		return svc_contracts.CloneHeader(headers), nil
	}
	credAccount := account
	if account.IsShadow() {
		resolved, err := svc_contracts.ResolveCredentialAccount(ctx, s.InternalAccountRepo, account)
		if err != nil {
			return nil, err
		}
		credAccount = resolved
	}
	if !credAccount.IsOpenAIAgentIdentity() {
		return svc_contracts.CloneHeader(headers), nil
	}
	refreshed := svc_contracts.CloneHeader(headers)
	if refreshed == nil {
		refreshed = make(http.Header)
	}
	authHeaders, err := svc_contracts.BuildAgentIdentityAuthenticationHeaders(ctx, s.InternalAccountRepo, s, &s.agentIdentityTaskMu, credAccount)
	if err != nil {
		return nil, err
	}
	refreshed.Set("Authorization", authHeaders.Get("Authorization"))
	return refreshed, nil
}

func (s *OpenAIGatewayService) recoverAgentIdentityTask(ctx context.Context, account *svc_contracts.Account, expectedTaskID string) error {
	if account != nil && account.IsShadow() {
		if resolved, err := svc_contracts.ResolveCredentialAccount(ctx, s.InternalAccountRepo, account); err == nil && resolved != nil && strings.TrimSpace(expectedTaskID) == "" {
			expectedTaskID = strings.TrimSpace(resolved.GetCredential("task_id"))
		}
	}
	return s.EnsureAgentIdentityTask(ctx, account, expectedTaskID)
}

func (s *OpenAIGatewayService) isAgentIdentityAccount(ctx context.Context, account *svc_contracts.Account) bool {
	if account == nil {
		return false
	}
	credAccount := account
	if account.IsShadow() {
		resolved, err := svc_contracts.ResolveCredentialAccount(ctx, s.InternalAccountRepo, account)
		if err != nil {
			return false
		}
		credAccount = resolved
	}
	return credAccount != nil && credAccount.IsOpenAIAgentIdentity()
}

func (s *OpenAIGatewayService) RedactAgentIdentitySensitiveBody(ctx context.Context, account *svc_contracts.Account, body []byte) []byte {
	if !s.isAgentIdentityAccount(ctx, account) {
		return body
	}
	return svc_contracts.RedactAgentIdentitySensitiveBodyForAccount(ctx, s.InternalAccountRepo, account, body)
}
