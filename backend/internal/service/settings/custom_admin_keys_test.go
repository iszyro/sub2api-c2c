//go:build unit

package settings_test

import (
	context "context"
	errors "errors"
	adminaccess "github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	strings "strings"
	testing "testing"
	time "time"
)

func TestScopedAdminKeyValidation(t *testing.T) {
	input := svc_settings.ScopedAdminKeyInput{Name: "测试", Enabled: true, AllowedIPs: []string{"192.0.2.0/24"}, Policy: adminaccess.Policy{}}
	if err := svc_settings.ValidateScopedAdminKeyInput(&input); err != nil {
		t.Fatal(err)
	}
	input.AllowedIPs = []string{"invalid"}
	if svc_settings.ValidateScopedAdminKeyInput(&input) == nil {
		t.Fatal("应拒绝无效 IP")
	}
	input.AllowedIPs = nil
	past := time.Now().Add(-time.Hour)
	input.ExpiresAt = &past
	if svc_settings.ValidateScopedAdminKeyInput(&input) == nil {
		t.Fatal("应拒绝过去的有效期")
	}
}

func TestScopedAdminKeySecret(t *testing.T) {
	key, hash, err := svc_settings.GenerateScopedAdminKey("abc")
	if err != nil {
		t.Fatal(err)
	}
	if key == hash || !svc_settings.VerifyScopedAdminKey(key, hash) || svc_settings.VerifyScopedAdminKey(key+"x", hash) {
		t.Fatal("密钥摘要校验错误")
	}
	if !svc_settings.ScopedAdminIPAllowed([]string{"192.0.2.0/24"}, "192.0.2.5") || svc_settings.ScopedAdminIPAllowed([]string{"192.0.2.0/24"}, "198.51.100.1") {
		t.Fatal("IP 范围错误")
	}
}

type scopedKeyMemoryRepo struct {
	item    *svc_settings.ScopedAdminKey
	deleted bool
}

func (r *scopedKeyMemoryRepo) ListScopedAdminKeys(context.Context) ([]*svc_settings.ScopedAdminKey, error) {
	if r.deleted {
		return []*svc_settings.ScopedAdminKey{}, nil
	}
	return []*svc_settings.ScopedAdminKey{r.item}, nil
}

func (r *scopedKeyMemoryRepo) GetScopedAdminKey(_ context.Context, id string) (*svc_settings.ScopedAdminKey, error) {
	if r.item == nil || r.item.ID != id {
		return nil, svc_settings.ErrScopedAdminKeyNotFound
	}
	copy := *r.item
	return &copy, nil
}

func (r *scopedKeyMemoryRepo) InsertScopedAdminKey(_ context.Context, k *svc_settings.ScopedAdminKey) error {
	copy := *k
	r.item = &copy
	return nil
}

func (r *scopedKeyMemoryRepo) UpdateScopedAdminKey(_ context.Context, k *svc_settings.ScopedAdminKey) error {
	copy := *k
	r.item = &copy
	return nil
}

func (r *scopedKeyMemoryRepo) TouchScopedAdminKey(context.Context, string, string, time.Time, string, time.Time) error {
	return nil
}

func (r *scopedKeyMemoryRepo) RevokeScopedAdminKey(_ context.Context, _ string, at time.Time) error {
	r.item.RevokedAt = &at
	return nil
}

func (r *scopedKeyMemoryRepo) DeleteScopedAdminKeyRecord(_ context.Context, id string, _ time.Time) error {
	if r.item == nil || r.item.ID != id || r.item.RevokedAt == nil || r.deleted {
		return svc_settings.ErrScopedAdminKeyNotFound
	}
	r.deleted = true
	return nil
}

func TestScopedAdminKeyLifecycle(t *testing.T) {
	repo := &scopedKeyMemoryRepo{}
	s := &svc_settings.SettingService{ScopedAdminKeyRepo: repo}
	ctx := context.Background()
	key, item, err := s.CreateScopedAdminKey(ctx, svc_settings.ScopedAdminKeyInput{Name: "集成", Enabled: true, AllowedIPs: []string{"192.0.2.0/24"}}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if item.CreatedBy != 42 || strings.Contains(item.Hash, key) {
		t.Fatal("存储不应包含原始密钥")
	}
	if _, err = s.AuthenticateScopedAdminKey(ctx, key, "192.0.2.1"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.AuthenticateScopedAdminKey(ctx, key, "198.51.100.1"); err == nil {
		t.Fatal("必须验证 IP")
	}
	next, _, err := s.RotateScopedAdminKey(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.AuthenticateScopedAdminKey(ctx, key, "192.0.2.1"); err == nil {
		t.Fatal("轮换必须即时撤销旧密钥")
	}
	if _, err = s.AuthenticateScopedAdminKey(ctx, next, "192.0.2.1"); err != nil {
		t.Fatal(err)
	}
	repo.item.Enabled = false
	if _, err = s.AuthenticateScopedAdminKey(ctx, next, "192.0.2.1"); err == nil {
		t.Fatal("停用必须生效")
	}
	repo.item.Enabled = true
	if err = s.RevokeScopedAdminKey(ctx, item.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.AuthenticateScopedAdminKey(ctx, next, "192.0.2.1"); err == nil {
		t.Fatal("撤销必须生效")
	}
	if _, _, err = s.RotateScopedAdminKey(ctx, item.ID); err == nil {
		t.Fatal("撤销不可轮换恢复")
	}
}

func (r *scopedKeyMemoryRepo) RotateScopedAdminKeyHash(_ context.Context, _ string, expectedHash, hash string, at time.Time) error {
	if r.item.Hash != expectedHash || r.item.RevokedAt != nil {
		return svc_settings.ErrScopedAdminKeyConflict
	}
	r.item.Hash = hash
	r.item.UpdatedAt = at
	return nil
}

func TestScopedAdminKeyPolicyValidationIsBadRequest(t *testing.T) {
	in := svc_settings.ScopedAdminKeyInput{Name: "测试", Policy: adminaccess.Policy{GlobalPermissions: []string{"*"}}}
	if err := svc_settings.ValidateScopedAdminKeyInput(&in); !infraerrors.IsBadRequest(err) {
		t.Fatalf("策略错误应为400，实际 %v", err)
	}
}

func TestScopedAdminKeyExpiredCanBeDisabledOrExtended(t *testing.T) {
	expired := time.Now().Add(-time.Hour)
	repo := &scopedKeyMemoryRepo{item: &svc_settings.ScopedAdminKey{ID: "expired", ScopedAdminKeyInput: svc_settings.ScopedAdminKeyInput{Name: "已过期", Enabled: true, ExpiresAt: &expired}}}
	s := &svc_settings.SettingService{ScopedAdminKeyRepo: repo}
	in := repo.item.ScopedAdminKeyInput
	in.Enabled = false
	in.Description = "停用过期密钥"
	if _, err := s.UpdateScopedAdminKey(context.Background(), "expired", in); err != nil {
		t.Fatal(err)
	}
	in.ExpiresAt = ptrScopedTime(time.Now().Add(time.Hour))
	if _, err := s.UpdateScopedAdminKey(context.Background(), "expired", in); err != nil {
		t.Fatal(err)
	}
	in.ExpiresAt = ptrScopedTime(time.Now().Add(-2 * time.Hour))
	if _, err := s.UpdateScopedAdminKey(context.Background(), "expired", in); err == nil {
		t.Fatal("不允许改为另一过去时间")
	}
}

type scopedKeyCASRepo struct {
	scopedKeyMemoryRepo
	rotateOnTouch bool
}

func (r *scopedKeyCASRepo) TouchScopedAdminKey(_ context.Context, id, hash string, updated time.Time, ip string, now time.Time) error {
	if r.rotateOnTouch {
		r.item.Hash = "new-hash"
		r.item.UpdatedAt = now
		return svc_settings.ErrScopedAdminKeyNotFound
	}
	if r.item.ID != id || r.item.Hash != hash || !r.item.UpdatedAt.Equal(updated) || !r.item.Enabled || r.item.RevokedAt != nil || (r.item.ExpiresAt != nil && !r.item.ExpiresAt.After(now)) {
		return svc_settings.ErrScopedAdminKeyNotFound
	}
	return nil
}

func TestScopedAdminKeyConcurrentRotationRejectsStaleAuthentication(t *testing.T) {
	repo := &scopedKeyCASRepo{rotateOnTouch: true}
	s := &svc_settings.SettingService{ScopedAdminKeyRepo: repo}
	key, _, err := s.CreateScopedAdminKey(context.Background(), svc_settings.ScopedAdminKeyInput{Name: "CAS", Enabled: true}, 2)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.AuthenticateScopedAdminKey(context.Background(), key, "192.0.2.1")
	if !errors.Is(err, svc_settings.ErrScopedAdminKeyInvalid) {
		t.Fatalf("并发轮换后的旧读取必须拒绝，实际 %v", err)
	}
}

func ptrScopedTime(t time.Time) *time.Time { return &t }

func TestScopedAdminKeyMappedCIDRAuthentication(t *testing.T) {
	for _, tc := range []struct {
		prefix, ip string
		allowed    bool
	}{
		{"::ffff:192.0.2.0/120", "192.0.2.9", true},
		{"::ffff:192.0.2.0/120", "::ffff:192.0.2.9", true},
		{"::ffff:192.0.2.0/120", "192.0.3.9", false},
		{"::ffff:192.0.2.0/120", "2001:db8::9", false},
		{"::ffff:192.0.2.9/128", "192.0.2.9", true},
		{"::ffff:192.0.2.9/128", "192.0.2.8", false},
		{"::ffff:0.0.0.0/96", "203.0.113.9", true},
		{"192.0.2.0/24", "::ffff:192.0.2.9", true},
		{"2001:db8::/32", "2001:db8::9", true},
		{"2001:db8::/32", "192.0.2.9", false},
		{"::ffff:192.0.2.9", "192.0.2.9", true},
	} {
		t.Run(tc.prefix+"_"+tc.ip, func(t *testing.T) {
			repo := &scopedKeyMemoryRepo{}
			settings := &svc_settings.SettingService{ScopedAdminKeyRepo: repo}
			key, _, err := settings.CreateScopedAdminKey(context.Background(), svc_settings.ScopedAdminKeyInput{Name: "CIDR验收", Enabled: true, AllowedIPs: []string{tc.prefix}}, 9)
			if err != nil {
				t.Fatal(err)
			}
			_, err = settings.AuthenticateScopedAdminKey(context.Background(), key, tc.ip)
			if tc.allowed && err != nil {
				t.Fatalf("合法CIDR被接受但范围内地址认证失败: %v", err)
			}
			if !tc.allowed && !errors.Is(err, svc_settings.ErrScopedAdminKeyInvalid) {
				t.Fatalf("范围外地址必须拒绝: %v", err)
			}
		})
	}
}
