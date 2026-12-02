//go:build unit

package gateway_test

import (
	context "context"
	ctxkey "github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_gateway "github.com/Wei-Shaw/sub2api/internal/service/gateway"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestSelectAccountForModelWithExclusions_UsesFallbackGroupForChannelRestriction(t *testing.T) {
	t.Parallel()

	groupID := int64(10)
	fallbackID := int64(11)
	ch := svc_gateway.Channel{
		ID:             1,
		Status:         svc_contracts.StatusActive,
		GroupIDs:       []int64{fallbackID},
		RestrictModels: true,
		ModelPricing: []svc_contracts.ChannelModelPricing{
			{Platform: svc_contracts.PlatformAnthropic, Models: []string{"claude-sonnet-4-6"}},
		},
	}
	channelSvc := newTestChannelService(makeStandardRepo(ch, map[int64]string{
		fallbackID: svc_contracts.PlatformAnthropic,
	}))
	accountRepo := &mockAccountRepoForPlatform{
		accounts: []svc_contracts.Account{
			{ID: 1, Platform: svc_contracts.PlatformAnthropic, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true},
		},
		accountsByID: map[int64]*svc_contracts.Account{},
	}
	for i := range accountRepo.accounts {
		accountRepo.accountsByID[accountRepo.accounts[i].ID] = &accountRepo.accounts[i]
	}
	groupRepo := &mockGroupRepoForGateway{
		groups: map[int64]*svc_contracts.Group{
			groupID: {
				ID:              groupID,
				Platform:        svc_contracts.PlatformAnthropic,
				Status:          svc_contracts.StatusActive,
				ClaudeCodeOnly:  true,
				FallbackGroupID: &fallbackID,
				Hydrated:        true,
			},
			fallbackID: {
				ID:       fallbackID,
				Platform: svc_contracts.PlatformAnthropic,
				Status:   svc_contracts.StatusActive,
				Hydrated: true,
			},
		},
	}

	svc := &svc_gateway.GatewayService{
		InternalAccountRepo:    accountRepo,
		InternalGroupRepo:      groupRepo,
		InternalChannelService: channelSvc,
		Cfg:                    testConfig(),
	}

	ctx := context.WithValue(context.Background(), ctxkey.Group, groupRepo.groups[groupID])
	account, err := svc.SelectAccountForModelWithExclusions(ctx, &groupID, "", "claude-sonnet-4-6", nil)
	require.NoError(t, err)
	require.NotNil(t, account)
	require.Equal(t, int64(1), account.ID)
}

func TestSelectAccountWithLoadAwareness_UsesFallbackGroupForChannelRestriction(t *testing.T) {
	t.Parallel()

	groupID := int64(10)
	fallbackID := int64(11)
	ch := svc_gateway.Channel{
		ID:             1,
		Status:         svc_contracts.StatusActive,
		GroupIDs:       []int64{fallbackID},
		RestrictModels: true,
		ModelPricing: []svc_contracts.ChannelModelPricing{
			{Platform: svc_contracts.PlatformAnthropic, Models: []string{"claude-sonnet-4-6"}},
		},
	}
	channelSvc := newTestChannelService(makeStandardRepo(ch, map[int64]string{
		fallbackID: svc_contracts.PlatformAnthropic,
	}))
	accountRepo := &mockAccountRepoForPlatform{
		accounts: []svc_contracts.Account{
			{ID: 1, Platform: svc_contracts.PlatformAnthropic, Priority: 1, Status: svc_contracts.StatusActive, Schedulable: true},
		},
		accountsByID: map[int64]*svc_contracts.Account{},
	}
	for i := range accountRepo.accounts {
		accountRepo.accountsByID[accountRepo.accounts[i].ID] = &accountRepo.accounts[i]
	}
	groupRepo := &mockGroupRepoForGateway{
		groups: map[int64]*svc_contracts.Group{
			groupID: {
				ID:              groupID,
				Platform:        svc_contracts.PlatformAnthropic,
				Status:          svc_contracts.StatusActive,
				ClaudeCodeOnly:  true,
				FallbackGroupID: &fallbackID,
				Hydrated:        true,
			},
			fallbackID: {
				ID:       fallbackID,
				Platform: svc_contracts.PlatformAnthropic,
				Status:   svc_contracts.StatusActive,
				Hydrated: true,
			},
		},
	}

	svc := &svc_gateway.GatewayService{
		InternalAccountRepo:    accountRepo,
		InternalGroupRepo:      groupRepo,
		InternalChannelService: channelSvc,
		Cfg:                    testConfig(),
	}

	ctx := context.WithValue(context.Background(), ctxkey.Group, groupRepo.groups[groupID])
	result, err := svc.SelectAccountWithLoadAwareness(ctx, &groupID, "", "claude-sonnet-4-6", nil, "", 0)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, result.Account)
	require.Equal(t, int64(1), result.Account.ID)
}
