package orchestration_test

import (
	context "context"
	errors "errors"
	model "github.com/Wei-Shaw/sub2api/internal/model"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_orchestration "github.com/Wei-Shaw/sub2api/internal/service/orchestration"
)

// Gateway tests load rules through the repository port and production constructor.
func newStubErrorPassthroughService(rules []*model.ErrorPassthroughRule) *svc_contracts.ErrorPassthroughService {
	return svc_orchestration.NewErrorPassthroughService(&staticErrorPassthroughRepo{rules: rules}, nil)
}

type staticErrorPassthroughRepo struct{ rules []*model.ErrorPassthroughRule }

func (r *staticErrorPassthroughRepo) List(context.Context) ([]*model.ErrorPassthroughRule, error) {
	return r.rules, nil
}

func (*staticErrorPassthroughRepo) GetByID(context.Context, int64) (*model.ErrorPassthroughRule, error) {
	return nil, errors.New("read-only error rule fixture")
}

func (*staticErrorPassthroughRepo) Create(context.Context, *model.ErrorPassthroughRule) (*model.ErrorPassthroughRule, error) {
	return nil, errors.New("read-only error rule fixture")
}

func (*staticErrorPassthroughRepo) Update(context.Context, *model.ErrorPassthroughRule) (*model.ErrorPassthroughRule, error) {
	return nil, errors.New("read-only error rule fixture")
}

func (*staticErrorPassthroughRepo) Delete(context.Context, int64) error {
	return errors.New("read-only error rule fixture")
}
