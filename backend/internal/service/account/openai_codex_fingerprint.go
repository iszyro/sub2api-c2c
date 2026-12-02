package account

import (
	"maps"

	"strings"

	"github.com/google/uuid"
)

// codexFingerprintMode 控制 OAuth 账号出站请求的设备指纹收敛强度。
// 多人共享同一 OAuth 账号时，每个用户的 Codex 客户端会携带各自不同的
// installation_id / session_id / thread_id，上游据此判定设备数和会话数。
// 收敛模式将这些标识改写为账号级恒定值，减少上游可见的设备/会话指纹。
type CodexFingerprintMode string

const (
	// codexFingerprintOff 不做任何收敛，原样透传客户端标识。
	// 这是默认值：收敛是显式 opt-in 的（见 GetCodexFingerprintMode）。
	CodexFingerprintOff CodexFingerprintMode = "off"
	// codexFingerprintDevice 仅收敛 installation_id 为账号级恒定值。
	// 上游看到 1 台设备 + 多会话（每用户各自的 session）。
	CodexFingerprintDevice CodexFingerprintMode = "device"
	// codexFingerprintSession 收敛 installation_id + session_id，
	// thread_id 按客户端原始 session-id 确定性派生（每个真实 Codex 会话一个独立线程）。
	// 上游看到 1 台设备 + 1 会话 + N 线程，最接近正常用户 spawn 子代理的模式。
	CodexFingerprintSession CodexFingerprintMode = "session"
	// codexFingerprintFull 收敛所有标识：installation_id + session_id + thread_id。
	// 上游看到 1 台设备 + 1 会话 + 1 线程，最激进。
	CodexFingerprintFull CodexFingerprintMode = "full"
)

const (
	CodexFingerprintModeExtraKey = "codex_fingerprint_mode"
	CodexFingerprintSeedExtraKey = "codex_fingerprint_seed"
)

func CanonicalCodexFingerprintSeed(value any) (string, bool) {
	raw, ok := value.(string)
	if !ok {
		return "", false
	}
	trimmed := strings.TrimSpace(raw)
	parsed, err := uuid.Parse(trimmed)
	if err != nil || parsed == uuid.Nil || trimmed != parsed.String() {
		return "", false
	}
	return trimmed, true
}

func NewCodexFingerprintSeed() string {
	return uuid.NewString()
}

func StripCodexFingerprintSeed(extra map[string]any) map[string]any {
	if extra == nil {
		return nil
	}
	stripped := maps.Clone(extra)
	delete(stripped, CodexFingerprintSeedExtraKey)
	return stripped
}

func CodexFingerprintModeFromExtra(extra map[string]any) CodexFingerprintMode {
	if extra == nil {
		return CodexFingerprintOff
	}
	raw, _ := extra[CodexFingerprintModeExtraKey].(string)
	switch CodexFingerprintMode(strings.TrimSpace(raw)) {
	case CodexFingerprintOff, CodexFingerprintDevice, CodexFingerprintSession, CodexFingerprintFull:
		return CodexFingerprintMode(strings.TrimSpace(raw))
	default:
		return CodexFingerprintOff
	}
}

func CodexFingerprintModeRequiresSeed(mode CodexFingerprintMode) bool {
	switch mode {
	case CodexFingerprintDevice, CodexFingerprintSession, CodexFingerprintFull:
		return true
	default:
		return false
	}
}

func CodexFingerprintSeed(extra map[string]any) (string, bool) {
	if extra == nil {
		return "", false
	}
	return CanonicalCodexFingerprintSeed(extra[CodexFingerprintSeedExtraKey])
}

func PrepareCodexFingerprintExtraForCreate(platform, accountType string, extra map[string]any) map[string]any {
	prepared := StripCodexFingerprintSeed(extra)
	if platform != PlatformOpenAI || (accountType != AccountTypeOAuth && accountType != AccountTypeSetupToken) || !CodexFingerprintModeRequiresSeed(CodexFingerprintModeFromExtra(prepared)) {
		return prepared
	}
	if prepared == nil {
		prepared = make(map[string]any, 1)
	}
	prepared[CodexFingerprintSeedExtraKey] = NewCodexFingerprintSeed()
	return prepared
}

func PrepareCodexFingerprintExtraForUpdate(account *Account, extra map[string]any) map[string]any {
	prepared := StripCodexFingerprintSeed(extra)
	if account == nil || !account.IsOpenAIOAuthLike() {
		return prepared
	}
	if seed, ok := CodexFingerprintSeed(account.Extra); ok {
		if prepared == nil {
			prepared = make(map[string]any, 1)
		}
		prepared[CodexFingerprintSeedExtraKey] = seed
		return prepared
	}
	if CodexFingerprintModeRequiresSeed(CodexFingerprintModeFromExtra(prepared)) {
		if prepared == nil {
			prepared = make(map[string]any, 1)
		}
		prepared[CodexFingerprintSeedExtraKey] = NewCodexFingerprintSeed()
	}
	return prepared
}

// GetCodexFingerprintMode 从账号 extra JSON 读取指纹收敛模式。
//
// **收敛是显式 opt-in**：未设置、空值或非法值一律按 off 处理，只有管理员
// 明确配置 device / session / full 才收敛。
//
// 历史：v0.1.175（#5553）把缺省值当作 session，导致升级后存量 OAuth 账号
// （普遍没有这个 extra 键）的每个非透传请求都被静默改写 installation /
// session / thread / turn / window 五类标识；#5555、#5556、#5582 报告的额度
// 缩水都卡在该版本边界，并有"回退 v0.1.173 即恢复"与"新账号开收敛后降额"
// 的 A/B 实测。上游的配额判定策略不可观测，因此这里取兼容安全的一侧：
// 不显式 opt-in 就保持 v0.1.175 之前的客户端身份（#5610）。
func (a *Account) GetCodexFingerprintMode() CodexFingerprintMode {
	if a == nil || !a.IsOpenAIOAuthLike() {
		return CodexFingerprintOff
	}
	return CodexFingerprintModeFromExtra(a.Extra)
}
