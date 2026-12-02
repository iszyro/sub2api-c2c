package credentials

import (
	errors "errors"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func withGrokCredentialFailureSnapshot(err error, account *svc_contracts.Account) error {
	if err == nil || account == nil || !account.IsGrokOAuth() {
		return err
	}
	var existing *svc_contracts.GrokCredentialFailureSnapshotError
	if errors.As(err, &existing) {
		return err
	}
	return &svc_contracts.GrokCredentialFailureSnapshotError{Cause: err, InternalSnapshot: svc_contracts.InternalGrokCredentialMutationSnapshot(account)}
}
