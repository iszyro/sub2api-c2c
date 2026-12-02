package contracts

import (
	sha256 "crypto/sha256"
	binary "encoding/binary"
	json "encoding/json"
	fmt "fmt"

	http "net/http"
	strings "strings"
	time "time"

	uuid "github.com/google/uuid"
)

// deriveStableUUIDv4 从种子确定性派生一个 UUIDv4 格式的字符串。
// 同一种子永远返回同一值。
func DeriveStableUUIDv4(seed string) string {
	h := sha256.Sum256([]byte(seed))
	b := h[:16]
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 1
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		binary.BigEndian.Uint32(b[0:4]),
		binary.BigEndian.Uint16(b[4:6]),
		binary.BigEndian.Uint16(b[6:8]),
		binary.BigEndian.Uint16(b[8:10]),
		b[10:16])
}

// resolveConvergedInstallationID 返回账号级恒定的 installation_id。
// 优先使用管理员配置的真实 device_id，无则从系统管理的账号随机种子确定性派生。
func ResolveConvergedInstallationID(account *Account, seed string) string {
	if account == nil {
		return ""
	}
	if deviceID := account.GetOpenAIDeviceID(); deviceID != "" {
		return deviceID
	}
	if seed == "" {
		return ""
	}
	return DeriveStableUUIDv4("sub2api:codex-install-id:v2:" + seed)
}

// resolveConvergedSessionID 返回账号级恒定的 session_id。
func ResolveConvergedSessionID(seed string) string {
	if seed == "" {
		return ""
	}
	return DeriveStableUUIDv4("sub2api:codex-session-id:v2:" + seed)
}

// resolveConvergedThreadID 按客户端原始 session-id 确定性派生 thread_id。
// 每个真实 Codex 会话（不同客户端启动实例）获得一个独立线程，
// 模拟正常用户 spawn 子代理或开多窗口的模式。
func ResolveConvergedThreadID(seed, clientSessionID string) string {
	if seed == "" || clientSessionID == "" {
		return ""
	}
	return DeriveStableUUIDv4("sub2api:codex-thread-id:v2:" + seed + ":" + clientSessionID)
}

// codexFingerprintIDs 收敛后的完整 ID 集合。
// 由 resolveCodexFingerprintIDs 一次性生成，同一个实例在头改写和体改写之间共享，
// 确保所有载体中的 turn_id 等随机字段一致。体改写时还会补记原始
// client_metadata.session_id，用于识别 root prompt_cache_key 的默认值。
type CodexFingerprintIDs struct {
	InternalAccountID             int64                `json:"-" yaml:"-" xml:"-"`
	InternalMode                  CodexFingerprintMode `json:"-" yaml:"-" xml:"-"`
	InstallationID                string               `json:"-" yaml:"-" xml:"-"`
	InternalSessionID             string               `json:"-" yaml:"-" xml:"-"`
	InternalThreadID              string               `json:"-" yaml:"-" xml:"-"`
	TurnID                        string               `json:"-" yaml:"-" xml:"-"`
	InternalWindowID              string               `json:"-" yaml:"-" xml:"-"`
	TurnStartedAtUnixMs           int64                `json:"-" yaml:"-" xml:"-"`
	OriginalBodySessionID         string               `json:"-" yaml:"-" xml:"-"`
	OriginalBodySessionIDCaptured bool                 `json:"-" yaml:"-" xml:"-"`
}

// resolveCodexFingerprintIDs 按收敛模式计算出站 ID 集合。
// clientSessionID 是客户端原始的 session-id 头值（连字符形式），用于 session 模式下
// 的 thread_id 派生——每个真实 Codex 会话得到一个独立线程。
// 返回 nil 表示 off 模式，不需要改写。
// 注意：包含随机生成的 turn_id，调用方必须只调用一次并共享结果给头改写和体改写。
func ResolveCodexFingerprintIDs(account *Account, clientSessionID string, mode CodexFingerprintMode) *CodexFingerprintIDs {
	if account == nil || mode == CodexFingerprintOff {
		return nil
	}
	seed, ok := CodexFingerprintSeed(account.Extra)
	if !ok {
		return nil
	}

	ids := &CodexFingerprintIDs{
		InternalAccountID:   account.ID,
		InternalMode:        mode,
		TurnStartedAtUnixMs: time.Now().UnixMilli(),
	}

	ids.InstallationID = ResolveConvergedInstallationID(account, seed)
	if ids.InstallationID == "" {
		return nil
	}

	switch mode {
	case CodexFingerprintDevice:
		return ids

	case CodexFingerprintSession:
		ids.InternalSessionID = ResolveConvergedSessionID(seed)
		ids.InternalThreadID = ResolveConvergedThreadID(seed, clientSessionID)
		if ids.InternalThreadID == "" {
			ids.InternalThreadID = ids.InternalSessionID
		}
		ids.TurnID = uuid.Must(uuid.NewV7()).String()
		ids.InternalWindowID = ids.InternalThreadID + ":0"
		return ids

	case CodexFingerprintFull:
		ids.InternalSessionID = ResolveConvergedSessionID(seed)
		ids.InternalThreadID = ids.InternalSessionID
		ids.TurnID = uuid.Must(uuid.NewV7()).String()
		ids.InternalWindowID = ids.InternalThreadID + ":0"
		return ids
	}

	return nil
}

// extractClientSessionID 从请求头中提取客户端原始的会话标识。
// 优先取 session-id（连字符形式，Codex CLI 标准），回退到 session_id（下划线形式）。
// 返回的值尚未被 isolateOpenAISessionID 改写，是客户端的真实标识。
func InternalExtractClientSessionID(h http.Header) string {
	if v := strings.TrimSpace(h.Get("session-id")); v != "" {
		return v
	}
	return strings.TrimSpace(h.Get("session_id"))
}

// resolveCodexFingerprintIDsFromRequest 从客户端原始请求头中提取 session-id，
// 结合账号配置一次性解析收敛 ID 集合。调用方应将返回的 ids 同时传给
// applyCodexFingerprintHeaders 和 applyCodexFingerprintClientMetadata。
func ResolveCodexFingerprintIDsFromRequest(account *Account, clientHeaders http.Header) *CodexFingerprintIDs {
	if account == nil {
		return nil
	}
	mode := account.GetCodexFingerprintMode()
	if mode == CodexFingerprintOff {
		return nil
	}
	clientSessionID := ""
	if clientHeaders != nil {
		clientSessionID = InternalExtractClientSessionID(clientHeaders)
	}
	return ResolveCodexFingerprintIDs(account, clientSessionID, mode)
}

// applyCodexFingerprintHeaders 按预计算的收敛 ID 改写出站 HTTP 头中的设备指纹。
// 在 buildUpstreamRequest 的白名单透传之后、enforceCodexIdentityHeaders 之前调用。
func ApplyCodexFingerprintHeaders(h http.Header, ids *CodexFingerprintIDs) {
	if h == nil || ids == nil {
		return
	}

	// 所有非 off 模式都收敛 installation_id
	h.Set("x-codex-installation-id", ids.InstallationID)

	if ids.InternalMode == CodexFingerprintDevice {
		rewriteCodexTurnMetadataFields(h, map[string]any{
			"installation_id": ids.InstallationID,
		})
		return
	}

	// session / full 模式：改写所有相关头
	h.Set("x-codex-window-id", ids.InternalWindowID)
	h.Set("x-client-request-id", ids.InternalThreadID)
	// 连字符形式和下划线形式都改写，保证一致
	h.Set("session-id", ids.InternalSessionID)
	h.Set("session_id", ids.InternalSessionID)
	h.Set("thread-id", ids.InternalThreadID)

	rewriteCodexTurnMetadataFields(h, map[string]any{
		"installation_id":         ids.InstallationID,
		"session_id":              ids.InternalSessionID,
		"thread_id":               ids.InternalThreadID,
		"turn_id":                 ids.TurnID,
		"window_id":               ids.InternalWindowID,
		"turn_started_at_unix_ms": ids.TurnStartedAtUnixMs,
	})
}

// rewriteCodexTurnMetadataFields 解析 x-codex-turn-metadata 头中的 JSON，
// 替换指定字段后回写。合法对象保留未指定字段（如 sandbox、thread_source）；
// 非法/非对象值重建为最小合法 metadata，避免 flat 与 embedded identity 分裂。
func rewriteCodexTurnMetadataFields(h http.Header, fields map[string]any) {
	raw := strings.TrimSpace(h.Get("x-codex-turn-metadata"))
	if raw == "" {
		return
	}
	var metadata map[string]any
	if err := json.Unmarshal([]byte(raw), &metadata); err != nil || metadata == nil {
		metadata = make(map[string]any, len(fields))
	}
	for k, v := range fields {
		metadata[k] = v
	}
	rebuilt, err := MarshalCodexTurnMetadata(metadata)
	if err != nil {
		return
	}
	h.Set("x-codex-turn-metadata", string(rebuilt))
}
