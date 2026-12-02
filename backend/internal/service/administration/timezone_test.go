// Preserve the UTC fixture used before these tests were split into domains.
package administration_test

import "github.com/Wei-Shaw/sub2api/internal/pkg/timezone"

func init() { _ = timezone.Init("UTC") }
