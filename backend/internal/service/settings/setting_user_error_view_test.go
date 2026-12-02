package settings_test

import (
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	testing "testing"
)

func TestSettingKeyAllowUserViewErrorRequests_Constant(t *testing.T) {
	if svc_settings.SettingKeyAllowUserViewErrorRequests != "allow_user_view_error_requests" {
		t.Fatalf("unexpected key: %s", svc_settings.SettingKeyAllowUserViewErrorRequests)
	}
}
