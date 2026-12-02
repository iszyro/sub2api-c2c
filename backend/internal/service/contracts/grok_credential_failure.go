package contracts

import (
	json "encoding/json"

	strings "strings"
)

// GrokCredentialMutationSnapshot is the credential identity observed when the
// request selected an account. Repository mutations compare all fields before
// quarantining that account so a concurrent refresh cannot be overwritten.
type GrokCredentialMutationSnapshot struct {
	CredentialsJSON string
	AccessToken     string
	RefreshToken    string
	TokenVersion    int64
	ProxyID         *int64
}

type GrokCredentialFailureSnapshotError struct {
	Cause            error                          `json:"-" yaml:"-" xml:"-"`
	InternalSnapshot GrokCredentialMutationSnapshot `json:"-" yaml:"-" xml:"-"`
}

func (e *GrokCredentialFailureSnapshotError) Error() string { return e.Cause.Error() }

func (e *GrokCredentialFailureSnapshotError) Unwrap() error { return e.Cause }

func InternalGrokCredentialMutationSnapshot(account *Account) GrokCredentialMutationSnapshot {
	if account == nil {
		return GrokCredentialMutationSnapshot{}
	}
	credentialsJSON := "null"
	if encoded, err := json.Marshal(account.Credentials); err == nil {
		credentialsJSON = string(encoded)
	}
	snapshot := GrokCredentialMutationSnapshot{
		CredentialsJSON: credentialsJSON,
		AccessToken:     strings.TrimSpace(account.GetGrokAccessToken()),
		RefreshToken:    strings.TrimSpace(account.GetGrokRefreshToken()),
		TokenVersion:    account.GetCredentialAsInt64("_token_version"),
	}
	if account.ProxyID != nil {
		proxyID := *account.ProxyID
		snapshot.ProxyID = &proxyID
	}
	return snapshot
}

func GrokCredentialProxyIDsEqual(left, right *int64) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}
