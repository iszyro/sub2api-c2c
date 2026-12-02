package contracts_test

import (
	time "time"
)

func timePtr(t time.Time) *time.Time { return &t }

func int64Ptr(v int64) *int64 { return &v }

func strPtr(v string) *string { return &v }
