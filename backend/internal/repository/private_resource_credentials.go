package repository

import (
	"context"
	"github.com/Wei-Shaw/sub2api/ent/account"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

func (r *accountRepository) privateAccountForWrite(a *service.Account) (*service.Account, error) {
	if a == nil {
		return nil, service.ErrAccountNilInput
	}
	copy := *a
	if a.OwnerUserID != nil {
		credentials, err := service.EncodePrivateResourceCredentials(r.privateEncryptor, a.Credentials)
		if err != nil {
			return nil, err
		}
		copy.Credentials = credentials
	}
	return &copy, nil
}

func (r *accountRepository) decodePrivateAccount(a *service.Account) *service.Account {
	if a == nil || a.OwnerUserID == nil || len(a.Credentials) == 0 {
		return a
	}
	credentials, err := service.DecodePrivateResourceCredentials(r.privateEncryptor, a.Credentials)
	if err != nil {
		a.Credentials = map[string]any{}
		a.Status, a.Schedulable = "error", false
		return a
	}
	a.Credentials = credentials
	return a
}

func (r *accountRepository) updatePrivateCredentials(ctx context.Context, id int64, credentials map[string]any) error {
	if scoped := r.accountTransactionScope(ctx); scoped != r {
		return scoped.updatePrivateCredentials(ctx, id, credentials)
	}
	encoded, err := service.EncodePrivateResourceCredentials(r.privateEncryptor, credentials)
	if err != nil {
		return err
	}
	n, err := r.client.Account.Update().Where(account.IDEQ(id), account.OwnerUserIDNotNil(), account.DeletedAtIsNil(), account.StatusNEQ("revoked")).SetCredentials(encoded).Save(ctx)
	if err != nil {
		return err
	}
	if n == 0 {
		return service.ErrResourceUnavailable
	}
	return nil
}
