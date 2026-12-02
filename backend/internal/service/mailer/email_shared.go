package mailer

import (
	"strings"
)

const (
	DefaultSiteName = "Sub2API"
)

// sanitizeEmailHeader removes CR/LF characters to prevent SMTP header injection.
func SanitizeEmailHeader(s string) string {
	return strings.NewReplacer("\r", "", "\n", "").Replace(s)
}
