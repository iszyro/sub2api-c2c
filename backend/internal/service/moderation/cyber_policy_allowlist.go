package moderation

// ContentModerationModeCyberLogOnly preserves upstream evidence while excluding
// these events from subsequent automatic-ban counts, even after whitelist removal.
const ContentModerationModeCyberLogOnly = "cyber_log_only"

const ContentModerationModeRiskControlLogOnly = "risk_control_log_only"
