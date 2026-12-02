//go:build unit

package entitlement_test

import (
	context "context"

	pagination "github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	time "time"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

type mockUserRepo struct {
	updateBalanceErr         error
	updateBalanceFn          func(ctx context.Context, id int64, amount float64) error
	deductBalanceFn          func(ctx context.Context, id int64, amount float64) error
	deductAvailableBalanceFn func(ctx context.Context, id int64, amount float64) (float64, error)
	getByIDUser              *svc_contracts.User
	getByIDErr               error
	identities               []svc_contracts.UserAuthIdentityRecord
	unbindIdentityErr        error
	unboundProviders         []string
	updateLastActiveErr      error
	updateLastActiveUserIDs  []int64
	updateLastActiveAt       []time.Time
	updateFn                 func(ctx context.Context, user *svc_contracts.User) error
	updateCalls              int
	updateFields             []svc_contracts.UserUpdateFields
	upsertAvatarFn           func(ctx context.Context, userID int64, input svc_contracts.UpsertUserAvatarInput) (*svc_contracts.UserAvatar, error)
	upsertAvatarArgs         []svc_contracts.UpsertUserAvatarInput
	deleteAvatarFn           func(ctx context.Context, userID int64) error
	deleteAvatarIDs          []int64
	getAvatarFn              func(ctx context.Context, userID int64) (*svc_contracts.UserAvatar, error)
	txCalls                  int
}

type mockUserRepoTxKey struct{}

type mockUserRepoTxState struct {
	getByIDUser      *svc_contracts.User
	upsertAvatarArgs []svc_contracts.UpsertUserAvatarInput
	deleteAvatarIDs  []int64
}

func (m *mockUserRepo) Create(context.Context, *svc_contracts.User) error { return nil }

func (m *mockUserRepo) CreateWithEmailAliasGuard(context.Context, *svc_contracts.User) error {
	return nil
}

func (m *mockUserRepo) GetByID(ctx context.Context, _ int64) (*svc_contracts.User, error) {
	if m.getByIDErr != nil {
		return nil, m.getByIDErr
	}
	if txState, _ := ctx.Value(mockUserRepoTxKey{}).(*mockUserRepoTxState); txState != nil && txState.getByIDUser != nil {
		cloned := *txState.getByIDUser
		return &cloned, nil
	}
	if m.getByIDUser != nil {
		cloned := *m.getByIDUser
		return &cloned, nil
	}
	return &svc_contracts.User{}, nil
}

func (m *mockUserRepo) GetByEmail(context.Context, string) (*svc_contracts.User, error) {
	return &svc_contracts.User{}, nil
}

func (m *mockUserRepo) GetFirstAdmin(context.Context) (*svc_contracts.User, error) {
	return &svc_contracts.User{}, nil
}

func (m *mockUserRepo) Update(ctx context.Context, user *svc_contracts.User, fields svc_contracts.UserUpdateFields) error {
	m.updateCalls++
	m.updateFields = append(m.updateFields, fields)
	if m.updateFn != nil {
		return m.updateFn(ctx, user)
	}
	return nil
}

func (m *mockUserRepo) Delete(context.Context, int64) error { return nil }

func (m *mockUserRepo) GetUserAvatar(ctx context.Context, userID int64) (*svc_contracts.UserAvatar, error) {
	if m.getAvatarFn != nil {
		return m.getAvatarFn(ctx, userID)
	}
	return nil, nil
}

func (m *mockUserRepo) UpsertUserAvatar(ctx context.Context, userID int64, input svc_contracts.UpsertUserAvatarInput) (*svc_contracts.UserAvatar, error) {
	if txState, _ := ctx.Value(mockUserRepoTxKey{}).(*mockUserRepoTxState); txState != nil {
		txState.upsertAvatarArgs = append(txState.upsertAvatarArgs, input)
		if txState.getByIDUser != nil {
			txState.getByIDUser.AvatarURL = input.URL
			txState.getByIDUser.AvatarSource = input.StorageProvider
			txState.getByIDUser.AvatarMIME = input.ContentType
			txState.getByIDUser.AvatarByteSize = input.ByteSize
			txState.getByIDUser.AvatarSHA256 = input.SHA256
		}
		if m.upsertAvatarFn != nil {
			return m.upsertAvatarFn(ctx, userID, input)
		}
		return &svc_contracts.UserAvatar{
			StorageProvider: input.StorageProvider,
			StorageKey:      input.StorageKey,
			URL:             input.URL,
			ContentType:     input.ContentType,
			ByteSize:        input.ByteSize,
			SHA256:          input.SHA256,
		}, nil
	}
	m.upsertAvatarArgs = append(m.upsertAvatarArgs, input)
	if m.upsertAvatarFn != nil {
		return m.upsertAvatarFn(ctx, userID, input)
	}
	return &svc_contracts.UserAvatar{
		StorageProvider: input.StorageProvider,
		StorageKey:      input.StorageKey,
		URL:             input.URL,
		ContentType:     input.ContentType,
		ByteSize:        input.ByteSize,
		SHA256:          input.SHA256,
	}, nil
}

func (m *mockUserRepo) DeleteUserAvatar(ctx context.Context, userID int64) error {
	if txState, _ := ctx.Value(mockUserRepoTxKey{}).(*mockUserRepoTxState); txState != nil {
		txState.deleteAvatarIDs = append(txState.deleteAvatarIDs, userID)
		if txState.getByIDUser != nil {
			txState.getByIDUser.AvatarURL = ""
			txState.getByIDUser.AvatarSource = ""
			txState.getByIDUser.AvatarMIME = ""
			txState.getByIDUser.AvatarByteSize = 0
			txState.getByIDUser.AvatarSHA256 = ""
		}
		if m.deleteAvatarFn != nil {
			return m.deleteAvatarFn(ctx, userID)
		}
		return nil
	}
	m.deleteAvatarIDs = append(m.deleteAvatarIDs, userID)
	if m.deleteAvatarFn != nil {
		return m.deleteAvatarFn(ctx, userID)
	}
	return nil
}

func (m *mockUserRepo) List(context.Context, pagination.PaginationParams) ([]svc_contracts.User, *pagination.PaginationResult, error) {
	return nil, nil, nil
}

func (m *mockUserRepo) ListWithFilters(context.Context, pagination.PaginationParams, svc_contracts.UserListFilters) ([]svc_contracts.User, *pagination.PaginationResult, error) {
	return nil, nil, nil
}

func (m *mockUserRepo) UpdateBalance(ctx context.Context, id int64, amount float64) error {
	if m.updateBalanceFn != nil {
		return m.updateBalanceFn(ctx, id, amount)
	}
	return m.updateBalanceErr
}

func (m *mockUserRepo) UpdateUserLastActiveAt(_ context.Context, userID int64, activeAt time.Time) error {
	m.updateLastActiveUserIDs = append(m.updateLastActiveUserIDs, userID)
	m.updateLastActiveAt = append(m.updateLastActiveAt, activeAt)
	return m.updateLastActiveErr
}

func (m *mockUserRepo) DeductBalance(ctx context.Context, id int64, amount float64) error {
	if m.deductBalanceFn != nil {
		return m.deductBalanceFn(ctx, id, amount)
	}
	return nil
}

func (m *mockUserRepo) DeductAvailableBalance(ctx context.Context, id int64, amount float64) (float64, error) {
	if m.deductAvailableBalanceFn != nil {
		return m.deductAvailableBalanceFn(ctx, id, amount)
	}
	return amount, nil
}

func (m *mockUserRepo) AdjustBalance(ctx context.Context, id int64, delta float64) (svc_contracts.BalanceChange, error) {
	panic("unexpected AdjustBalance call")
}

func (m *mockUserRepo) SetBalance(ctx context.Context, id int64, value float64) (svc_contracts.BalanceChange, error) {
	panic("unexpected SetBalance call")
}

func (m *mockUserRepo) UpdateConcurrency(context.Context, int64, int) error { return nil }

func (m *mockUserRepo) ExistsByEmail(context.Context, string) (bool, error) { return false, nil }

func (m *mockUserRepo) ExistsByEmailAlias(context.Context, string) (bool, error) {
	return false, nil
}

func (m *mockUserRepo) RemoveGroupFromAllowedGroups(context.Context, int64) (int64, error) {
	return 0, nil
}

func (m *mockUserRepo) BatchSetConcurrency(context.Context, []int64, int) (int, error) { return 0, nil }

func (m *mockUserRepo) BatchAddConcurrency(context.Context, []int64, int) (int, error) { return 0, nil }

func (m *mockUserRepo) BatchUpdateLimits(context.Context, []int64, *int, *int) (int, error) {
	return 0, nil
}

func (m *mockUserRepo) AddGroupToAllowedGroups(context.Context, int64, int64) error { return nil }

func (m *mockUserRepo) ListUserAuthIdentities(context.Context, int64) ([]svc_contracts.UserAuthIdentityRecord, error) {
	out := make([]svc_contracts.UserAuthIdentityRecord, len(m.identities))
	copy(out, m.identities)
	return out, nil
}

func (m *mockUserRepo) GetLatestUsedAtByUserIDs(context.Context, []int64) (map[int64]*time.Time, error) {
	return map[int64]*time.Time{}, nil
}

func (m *mockUserRepo) GetLatestUsedAtByUserID(context.Context, int64) (*time.Time, error) {
	return nil, nil
}

func (m *mockUserRepo) UpdateTotpSecret(context.Context, int64, *string) error { return nil }

func (m *mockUserRepo) EnableTotp(context.Context, int64) error { return nil }

func (m *mockUserRepo) DisableTotp(context.Context, int64) error { return nil }

func (m *mockUserRepo) RemoveGroupFromUserAllowedGroups(context.Context, int64, int64) error {
	return nil
}

func (m *mockUserRepo) UnbindUserAuthProvider(_ context.Context, _ int64, provider string) error {
	if m.unbindIdentityErr != nil {
		return m.unbindIdentityErr
	}
	m.unboundProviders = append(m.unboundProviders, provider)
	filtered := m.identities[:0]
	for _, identity := range m.identities {
		if identity.ProviderType == provider {
			continue
		}
		filtered = append(filtered, identity)
	}
	m.identities = append([]svc_contracts.UserAuthIdentityRecord(nil), filtered...)
	return nil
}

func (m *mockUserRepo) GetByIDIncludeDeleted(ctx context.Context, id int64) (*svc_contracts.User, error) {
	return m.GetByID(ctx, id)
}

func (m *mockUserRepo) WithUserProfileIdentityTx(ctx context.Context, fn func(txCtx context.Context) error) error {
	m.txCalls++
	txState := &mockUserRepoTxState{
		upsertAvatarArgs: append([]svc_contracts.UpsertUserAvatarInput(nil), m.upsertAvatarArgs...),
		deleteAvatarIDs:  append([]int64(nil), m.deleteAvatarIDs...),
	}
	if m.getByIDUser != nil {
		userCopy := *m.getByIDUser
		txState.getByIDUser = &userCopy
	}
	err := fn(context.WithValue(ctx, mockUserRepoTxKey{}, txState))
	if err != nil {
		return err
	}
	m.getByIDUser = txState.getByIDUser
	m.upsertAvatarArgs = txState.upsertAvatarArgs
	m.deleteAvatarIDs = txState.deleteAvatarIDs
	return nil
}
