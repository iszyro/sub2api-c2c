package settings

import (
	json "encoding/json"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// marshalNotifyEmails serializes []NotifyEmailEntry to JSON string.
func MarshalNotifyEmails(entries []svc_contracts.NotifyEmailEntry) string {
	if len(entries) == 0 {
		return "[]"
	}
	data, err := json.Marshal(entries)
	if err != nil {
		return "[]"
	}
	return string(data)
}
