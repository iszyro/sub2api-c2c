//go:build unit

package administration_test

import (
	context "context"
	svc_administration "github.com/Wei-Shaw/sub2api/internal/service/administration"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

// groupPlatformRepoStub 只实现 UpdateGroup 走到的两个方法，其余靠内嵌接口占位。
type groupPlatformRepoStub struct {
	svc_contracts.GroupRepository
	group   *svc_contracts.Group
	updated *svc_contracts.Group
}

func (r *groupPlatformRepoStub) GetByID(_ context.Context, _ int64) (*svc_contracts.Group, error) {
	cloned := *r.group
	return &cloned, nil
}

func (r *groupPlatformRepoStub) Update(_ context.Context, group *svc_contracts.Group) error {
	r.updated = group
	return nil
}

type channelCacheInvalidatorSpy struct {
	calls int
}

func (s *channelCacheInvalidatorSpy) InvalidateCache() { s.calls++ }

// 渠道缓存持有 groupID → platform，而渠道定价/模型映射/模型白名单都按平台严格隔离。
// 改了分组平台却不失效缓存，最长 10 分钟内这些查找仍按旧平台匹配（静默走错价）。
func TestUpdateGroupInvalidatesChannelCacheOnPlatformChange(t *testing.T) {
	tests := []struct {
		name          string
		fromPlatform  string
		inputPlatform string
		wantCalls     int
	}{
		{
			name:          "platform changed invalidates",
			fromPlatform:  svc_contracts.PlatformAnthropic,
			inputPlatform: svc_contracts.PlatformOpenAI,
			wantCalls:     1,
		},
		{
			name:          "same platform does not invalidate",
			fromPlatform:  svc_contracts.PlatformAnthropic,
			inputPlatform: svc_contracts.PlatformAnthropic,
			wantCalls:     0,
		},
		{
			// 请求里不带 platform 字段时不应该动缓存
			name:          "platform omitted does not invalidate",
			fromPlatform:  svc_contracts.PlatformAnthropic,
			inputPlatform: "",
			wantCalls:     0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &groupPlatformRepoStub{group: &svc_contracts.Group{ID: 7, Name: "g", Platform: tt.fromPlatform}}
			spy := &channelCacheInvalidatorSpy{}
			svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo, InternalChannelCacheInvalidator: spy}

			got, err := svc.UpdateGroup(context.Background(), 7, &svc_contracts.UpdateGroupInput{Platform: tt.inputPlatform})
			require.NoError(t, err)
			require.NotNil(t, got)
			require.Equal(t, tt.wantCalls, spy.calls)
		})
	}
}

// 依赖可以不注入（例如测试或裁剪构建），此时不应 panic——缓存靠 TTL 自然重建。
func TestUpdateGroupWithoutChannelCacheInvalidator(t *testing.T) {
	repo := &groupPlatformRepoStub{group: &svc_contracts.Group{ID: 7, Name: "g", Platform: svc_contracts.PlatformAnthropic}}
	svc := &svc_administration.AdminServiceImpl{InternalGroupRepo: repo}

	got, err := svc.UpdateGroup(context.Background(), 7, &svc_contracts.UpdateGroupInput{Platform: svc_contracts.PlatformOpenAI})
	require.NoError(t, err)
	require.Equal(t, svc_contracts.PlatformOpenAI, got.Platform)
}
