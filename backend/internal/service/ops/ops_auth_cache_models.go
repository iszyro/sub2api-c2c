package ops

type APIKeyAuthLookupMetrics struct {
	Total    uint64 `json:"total"`
	Rejected uint64 `json:"rejected"`
	InFlight int64  `json:"in_flight"`
	Capacity int    `json:"capacity"`
}

type AuthCacheInvalidationSubscriberHealth struct {
	Connected bool   `json:"connected"`
	Failures  uint64 `json:"failures"`
}

type InvalidAuthAbuseHealth struct {
	Enabled       bool   `json:"enabled"`
	Tracked       int64  `json:"tracked"`
	Capacity      int64  `json:"capacity"`
	Recorded      uint64 `json:"recorded"`
	Blocks        uint64 `json:"blocks"`
	Rejected      uint64 `json:"rejected"`
	Expired       uint64 `json:"expired"`
	Overflowed    uint64 `json:"overflowed"`
	GlobalBlocked uint64 `json:"global_blocked"`
}
