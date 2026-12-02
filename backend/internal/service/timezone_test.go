// Preserve the UTC fixture used before these tests were split into domains.
package service

import "github.com/Wei-Shaw/sub2api/internal/pkg/timezone"

func init() { _ = timezone.Init("UTC") }
