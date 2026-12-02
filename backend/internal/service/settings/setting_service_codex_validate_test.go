package settings_test

import (
	svc_settings "github.com/Wei-Shaw/sub2api/internal/service/settings"
	require "github.com/stretchr/testify/require"
	testing "testing"
)

func TestValidateCodexClientEntriesJSON(t *testing.T) {
	require.NoError(t, svc_settings.ValidateCodexClientEntriesJSON(""), "空=合法（禁用）")
	require.NoError(t, svc_settings.ValidateCodexClientEntriesJSON("   "), "空白=合法")
	require.NoError(t, svc_settings.ValidateCodexClientEntriesJSON(`[]`), "空数组合法")
	require.NoError(t, svc_settings.ValidateCodexClientEntriesJSON(`[{"originator":"opencode","ua_contains":["opencode/"]}]`), "合法条目")
	require.NoError(t, svc_settings.ValidateCodexClientEntriesJSON(`[{"originator":"evil"}]`), "仅 originator 合法")

	require.Error(t, svc_settings.ValidateCodexClientEntriesJSON("not-json"), "非 JSON 应报错")
	require.Error(t, svc_settings.ValidateCodexClientEntriesJSON(`{"originator":"x"}`), "对象非数组应报错")
	require.Error(t, svc_settings.ValidateCodexClientEntriesJSON(`[1,2,3]`), "非对象数组应报错")
}

func TestValidateCodexWhitelistEntriesJSON(t *testing.T) {
	require.NoError(t, svc_settings.ValidateCodexWhitelistEntriesJSON(""), "空=合法（禁用）")
	require.NoError(t, svc_settings.ValidateCodexWhitelistEntriesJSON("   "), "空白=合法")
	require.NoError(t, svc_settings.ValidateCodexWhitelistEntriesJSON(`[]`), "空数组合法")
	require.NoError(t, svc_settings.ValidateCodexWhitelistEntriesJSON(`[{"originator":"opencode","ua_contains":["opencode/"]}]`), "完整条目合法")

	// 白名单专属（双因子 AND）：会静默失效的条目应在写入时即报错
	require.Error(t, svc_settings.ValidateCodexWhitelistEntriesJSON(`[{"originator":"evil"}]`), "仅 originator(白名单会静默失效)应报错")
	require.Error(t, svc_settings.ValidateCodexWhitelistEntriesJSON(`[{"originator":"x","ua_contains":[]}]`), "空 ua_contains 应报错")
	require.Error(t, svc_settings.ValidateCodexWhitelistEntriesJSON(`[{"originator":"x","ua_contains":["a/",""]}]`), "含空白 marker 应报错")
	require.Error(t, svc_settings.ValidateCodexWhitelistEntriesJSON(`[{"ua_contains":["a/"]}]`), "缺 originator 应报错")

	// 结构错误沿用基础校验
	require.Error(t, svc_settings.ValidateCodexWhitelistEntriesJSON("not-json"), "非 JSON 应报错")
	require.Error(t, svc_settings.ValidateCodexWhitelistEntriesJSON(`{"originator":"x"}`), "对象非数组应报错")
}

func TestValidateEngineFingerprintSignalsJSON_ServiceWrapper(t *testing.T) {
	require.NoError(t, svc_settings.ValidateEngineFingerprintSignalsJSON(""))
	require.NoError(t, svc_settings.ValidateEngineFingerprintSignalsJSON(`[{"type":"header_prefix","match":["x-codex-"],"required":true}]`))
	require.Error(t, svc_settings.ValidateEngineFingerprintSignalsJSON(`[{"type":"bogus","match":["x"]}]`))
}
