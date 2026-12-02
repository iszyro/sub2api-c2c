//go:build unit

package settings_test

import (
	context "context"
	json "encoding/json"
	errors "errors"
	fmt "fmt"
	config "github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

type writableSettingRepoStub struct {
	*settingRepoStub
	setCalls int
	setErr   error
}

func newWritableSettingRepoStub(values map[string]string) *writableSettingRepoStub {
	if values == nil {
		values = map[string]string{}
	}
	return &writableSettingRepoStub{settingRepoStub: &settingRepoStub{values: values}}
}

func (s *writableSettingRepoStub) Set(_ context.Context, key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.setCalls++
	if s.setErr != nil {
		return s.setErr
	}
	s.values[key] = value
	return nil
}

func TestNormalizeRegistrationEmailBlacklistEntry(t *testing.T) {
	cases := []struct {
		raw  string
		want string
		ok   bool
	}{
		{raw: "  Alice@Gmail.COM ", want: "alice@gmail.com", ok: true},
		{raw: "a.b+tag@googlemail.com", want: "a.b+tag@googlemail.com", ok: true},
		{raw: "user@example.com.", want: "user@example.com", ok: true},
		{raw: "", ok: false},
		{raw: "@gmail.com", ok: false},
		{raw: "user@", ok: false},
		{raw: "user", ok: false},
		{raw: "a@b@gmail.com", ok: false},
		{raw: "user@localhost", ok: false},
		{raw: "us er@gmail.com", ok: false},
		{raw: "user@bad_domain.com", ok: false},
		{raw: fmt.Sprintf("%065d@gmail.com", 0), ok: false},
	}
	for _, tc := range cases {
		got, ok := svc_contracts.NormalizeRegistrationEmailBlacklistEntry(tc.raw)
		require.Equal(t, tc.ok, ok, tc.raw)
		require.Equal(t, tc.want, got, tc.raw)
	}
}

func TestNormalizeRegistrationEmailBlacklist_DedupesAndKeepsOrder(t *testing.T) {
	got, err := svc_settings.NormalizeRegistrationEmailBlacklist([]string{
		"B@gmail.com", " ", "a@googlemail.com", "b@gmail.com", "A@googlemail.com",
	})
	require.NoError(t, err)
	require.Equal(t, []string{"b@gmail.com", "a@googlemail.com"}, got)
}

func TestNormalizeRegistrationEmailBlacklist_RejectsInvalidEntries(t *testing.T) {
	_, err := svc_settings.NormalizeRegistrationEmailBlacklist([]string{"ok@gmail.com", "bad", "also bad@gmail.com"})
	require.Error(t, err)
	appErr := infraerrors.FromError(err)
	require.Equal(t, "EMAIL_BLACKLIST_INVALID_ENTRY", appErr.Reason)
	require.Equal(t, "2", appErr.Metadata["invalid_count"])
	require.Contains(t, appErr.Message, "bad")
}

func TestNormalizeRegistrationEmailBlacklist_RejectsOversizedList(t *testing.T) {
	emails := make([]string, svc_contracts.MaxRegistrationEmailBlacklistSize+1)
	for i := range emails {
		emails[i] = fmt.Sprintf("u%d@example.com", i)
	}
	_, err := svc_settings.NormalizeRegistrationEmailBlacklist(emails)
	require.Error(t, err)
	require.Equal(t, "EMAIL_BLACKLIST_TOO_LARGE", infraerrors.FromError(err).Reason)

	got, err := svc_settings.NormalizeRegistrationEmailBlacklist(emails[:svc_contracts.MaxRegistrationEmailBlacklistSize])
	require.NoError(t, err)
	require.Len(t, got, svc_contracts.MaxRegistrationEmailBlacklistSize)
}

func TestParseRegistrationEmailBlacklist_SkipsInvalidAndMalformed(t *testing.T) {
	require.Equal(t, []string{}, svc_settings.ParseRegistrationEmailBlacklist(""))
	require.Equal(t, []string{}, svc_settings.ParseRegistrationEmailBlacklist("not json"))
	require.Equal(t,
		[]string{"a@gmail.com", "b@example.com"},
		svc_settings.ParseRegistrationEmailBlacklist(`["A@gmail.com","bad","b@example.com","a@gmail.com"]`),
	)
}

func TestSettingService_IsRegistrationEmailBlacklisted_MatchesInboxIdentity(t *testing.T) {
	repo := &settingRepoStub{values: map[string]string{
		svc_contracts.SettingKeyRegistrationEmailBlacklist: `["john.doe@gmail.com","sales@company.example"]`,
	}}
	svc := svc_settings.NewSettingService(repo, &config.Config{})
	ctx := context.Background()

	for _, email := range []string{
		"john.doe@gmail.com",
		"JohnDoe@gmail.com",
		"j.o.h.n.d.o.e+spam@googlemail.com",
		"johndoe@gmail.com.",
		"sales@company.example",
		"sales+x@company.example",
	} {
		require.True(t, svc.IsRegistrationEmailBlacklisted(ctx, email), email)
	}
	for _, email := range []string{
		"john.doe2@gmail.com",
		"s.ales@company.example",
		"sales@other.example",
		"not-an-email",
		"",
	} {
		require.False(t, svc.IsRegistrationEmailBlacklisted(ctx, email), email)
	}
}

func expireRegistrationEmailBlacklistCache(svc *svc_settings.SettingService) {
	if cached, ok := svc.RegistrationEmailBlacklistCache.Load().(*svc_settings.RegistrationEmailBlacklistIndex); ok && cached != nil {
		svc.RegistrationEmailBlacklistCache.Store(&svc_settings.RegistrationEmailBlacklistIndex{Identities: cached.Identities})
	}
}

func TestSettingService_IsRegistrationEmailBlacklisted_CachesUntilTTL(t *testing.T) {
	repo := &settingRepoStub{values: map[string]string{
		svc_contracts.SettingKeyRegistrationEmailBlacklist: `["first@gmail.com"]`,
	}}
	svc := svc_settings.NewSettingService(repo, &config.Config{})
	ctx := context.Background()

	require.True(t, svc.IsRegistrationEmailBlacklisted(ctx, "first@gmail.com"))
	require.False(t, svc.IsRegistrationEmailBlacklisted(ctx, "other@gmail.com"))
	require.Equal(t, 1, repo.getValueCalls)

	repo.mu.Lock()
	repo.values[svc_contracts.SettingKeyRegistrationEmailBlacklist] = `["second@gmail.com"]`
	repo.mu.Unlock()
	require.True(t, svc.IsRegistrationEmailBlacklisted(ctx, "first@gmail.com"), "cached list is served within TTL")
	require.Equal(t, 1, repo.getValueCalls)

	expireRegistrationEmailBlacklistCache(svc)
	require.False(t, svc.IsRegistrationEmailBlacklisted(ctx, "first@gmail.com"))
	require.True(t, svc.IsRegistrationEmailBlacklisted(ctx, "second@gmail.com"))
	require.Equal(t, 2, repo.getValueCalls)
}

func TestSettingService_IsRegistrationEmailBlacklisted_CachesMissingSetting(t *testing.T) {
	repo := &settingRepoStub{values: map[string]string{}}
	svc := svc_settings.NewSettingService(repo, &config.Config{})
	ctx := context.Background()

	require.False(t, svc.IsRegistrationEmailBlacklisted(ctx, "anyone@gmail.com"))
	require.False(t, svc.IsRegistrationEmailBlacklisted(ctx, "anyone@gmail.com"))
	require.Equal(t, 1, repo.getValueCalls)
}

func TestSettingService_IsRegistrationEmailBlacklisted_ReadFailureDoesNotBlock(t *testing.T) {
	svc := svc_settings.NewSettingService(&settingRepoStub{err: errors.New("db down")}, &config.Config{})
	require.False(t, svc.IsRegistrationEmailBlacklisted(context.Background(), "anyone@gmail.com"))
}

func TestSettingService_IsRegistrationEmailBlacklisted_ReadFailureKeepsLastKnownList(t *testing.T) {
	repo := &settingRepoStub{values: map[string]string{
		svc_contracts.SettingKeyRegistrationEmailBlacklist: `["blocked@gmail.com"]`,
	}}
	svc := svc_settings.NewSettingService(repo, &config.Config{})
	ctx := context.Background()
	require.True(t, svc.IsRegistrationEmailBlacklisted(ctx, "blocked@gmail.com"))

	repo.mu.Lock()
	repo.err = errors.New("db down")
	repo.mu.Unlock()
	expireRegistrationEmailBlacklistCache(svc)
	require.True(t, svc.IsRegistrationEmailBlacklisted(ctx, "blocked@gmail.com"))

	cached, ok := svc.RegistrationEmailBlacklistCache.Load().(*svc_settings.RegistrationEmailBlacklistIndex)
	require.True(t, ok)
	require.LessOrEqual(t, cached.InternalExpiresAt, time.Now().Add(svc_settings.RegistrationEmailBlacklistErrorTTL).UnixNano())
}

// blockingBlacklistRepoStub 让下一次读取名单停在返回旧值之前，用来构造刷新与保存交错的时序。
type blockingBlacklistRepoStub struct {
	*writableSettingRepoStub
	blockNext bool
	entered   chan struct{}
	release   chan struct{}
	saved     chan struct{}
}

func (s *blockingBlacklistRepoStub) GetValue(ctx context.Context, key string) (string, error) {
	value, err := s.writableSettingRepoStub.GetValue(ctx, key)
	s.mu.Lock()
	block := s.blockNext
	s.blockNext = false
	s.mu.Unlock()
	if block {
		close(s.entered)
		<-s.release
	}
	return value, err
}

func (s *blockingBlacklistRepoStub) Set(ctx context.Context, key, value string) error {
	err := s.writableSettingRepoStub.Set(ctx, key, value)
	close(s.saved)
	return err
}

func TestSettingService_SetRegistrationEmailBlacklist_NotOverwrittenByInFlightRefresh(t *testing.T) {
	repo := &blockingBlacklistRepoStub{
		writableSettingRepoStub: newWritableSettingRepoStub(map[string]string{
			svc_contracts.SettingKeyRegistrationEmailBlacklist: `["old@gmail.com"]`,
		}),
		entered: make(chan struct{}),
		release: make(chan struct{}),
		saved:   make(chan struct{}),
	}
	svc := svc_settings.NewSettingService(repo, &config.Config{})
	ctx := context.Background()
	require.True(t, svc.IsRegistrationEmailBlacklisted(ctx, "old@gmail.com"))
	expireRegistrationEmailBlacklistCache(svc)

	repo.mu.Lock()
	repo.blockNext = true
	repo.mu.Unlock()
	refreshDone := make(chan struct{})
	go func() {
		defer close(refreshDone)
		svc.IsRegistrationEmailBlacklisted(ctx, "old@gmail.com")
	}()
	<-repo.entered

	saveDone := make(chan error, 1)
	go func() {
		_, _, err := svc.SetRegistrationEmailBlacklist(ctx, []string{"new@gmail.com"})
		saveDone <- err
	}()
	<-repo.saved
	close(repo.release)
	<-refreshDone
	require.NoError(t, <-saveDone)

	require.True(t, svc.IsRegistrationEmailBlacklisted(ctx, "new@gmail.com"))
	require.False(t, svc.IsRegistrationEmailBlacklisted(ctx, "old@gmail.com"))
}

func TestSettingService_SetRegistrationEmailBlacklist_ReportsAddedAndPersists(t *testing.T) {
	repo := newWritableSettingRepoStub(map[string]string{
		svc_contracts.SettingKeyRegistrationEmailBlacklist: `["old@gmail.com","keep@gmail.com"]`,
	})
	svc := svc_settings.NewSettingService(repo, &config.Config{})
	ctx := context.Background()
	require.True(t, svc.IsRegistrationEmailBlacklisted(ctx, "old@gmail.com"))

	saved, added, err := svc.SetRegistrationEmailBlacklist(ctx, []string{"Keep@gmail.com", "new@gmail.com", "new@gmail.com"})
	require.NoError(t, err)
	require.Equal(t, []string{"keep@gmail.com", "new@gmail.com"}, saved)
	require.Equal(t, []string{"new@gmail.com"}, added)

	var stored []string
	require.NoError(t, json.Unmarshal([]byte(repo.values[svc_contracts.SettingKeyRegistrationEmailBlacklist]), &stored))
	require.Equal(t, saved, stored)
	require.True(t, svc.IsRegistrationEmailBlacklisted(ctx, "n.e.w@googlemail.com"))
	require.False(t, svc.IsRegistrationEmailBlacklisted(ctx, "old@gmail.com"))

	saved, added, err = svc.SetRegistrationEmailBlacklist(ctx, []string{})
	require.NoError(t, err)
	require.Empty(t, saved)
	require.Empty(t, added)
	require.Equal(t, "[]", repo.values[svc_contracts.SettingKeyRegistrationEmailBlacklist])
}

func TestSettingService_SetRegistrationEmailBlacklist_InvalidEntryDoesNotWrite(t *testing.T) {
	repo := newWritableSettingRepoStub(map[string]string{
		svc_contracts.SettingKeyRegistrationEmailBlacklist: `["old@gmail.com"]`,
	})
	svc := svc_settings.NewSettingService(repo, &config.Config{})

	_, _, err := svc.SetRegistrationEmailBlacklist(context.Background(), []string{"ok@gmail.com", "broken"})
	require.Error(t, err)
	require.Zero(t, repo.setCalls)
	require.Equal(t, `["old@gmail.com"]`, repo.values[svc_contracts.SettingKeyRegistrationEmailBlacklist])
}

func TestSettingService_SetRegistrationEmailBlacklist_ReadFailureDoesNotWrite(t *testing.T) {
	repo := newWritableSettingRepoStub(nil)
	repo.err = errors.New("db down")
	svc := svc_settings.NewSettingService(repo, &config.Config{})

	_, _, err := svc.SetRegistrationEmailBlacklist(context.Background(), []string{"ok@gmail.com"})
	require.Error(t, err)
	require.Zero(t, repo.setCalls)
}
