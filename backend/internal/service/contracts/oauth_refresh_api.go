package contracts

import (
	context "context"
	errors "errors"
)

var (
	ErrOAuthRefreshAccountRereadFailed = errors.New("oauth refresh account reread failed")
	ErrOAuthRefreshAccountStateChanged = errors.New("oauth refresh account state changed")
	ErrOAuthRefreshCredentialPersist   = errors.New("oauth refresh credential persistence failed")
)

type ContextMutex struct {
	token chan struct{}
}

func NewContextMutex() *ContextMutex {
	return &ContextMutex{token: make(chan struct{}, 1)}
}

func (m *ContextMutex) Lock(ctx context.Context) error {
	select {
	case m.token <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (m *ContextMutex) Unlock() {
	<-m.token
}
