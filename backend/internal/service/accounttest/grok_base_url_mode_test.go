//go:build unit

package accounttest_test

import (
	context "context"
	fmt "fmt"

	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
)

type grokBaseURLSettingRepoStub struct{ values map[string]string }

func (r *grokBaseURLSettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	if value, ok := r.values[key]; ok {
		return value, nil
	}
	return "", fmt.Errorf("setting %s not found", key)
}

func (r *grokBaseURLSettingRepoStub) Get(context.Context, string) (*svc_settings.Setting, error) {
	return nil, fmt.Errorf("unused")
}

func (r *grokBaseURLSettingRepoStub) Set(context.Context, string, string) error { return nil }

func (r *grokBaseURLSettingRepoStub) GetMultiple(context.Context, []string) (map[string]string, error) {
	return r.values, nil
}

func (r *grokBaseURLSettingRepoStub) SetMultiple(context.Context, map[string]string) error {
	return nil
}

func (r *grokBaseURLSettingRepoStub) GetAll(context.Context) (map[string]string, error) {
	return r.values, nil
}

func (r *grokBaseURLSettingRepoStub) Delete(context.Context, string) error { return nil }
