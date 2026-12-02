package orchestration

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
	strings "strings"
)

// headerWireOrderSet 用于快速判断某个 key 是否在 headerWireOrder 中（按 lowercase 匹配）。
var headerWireOrderSet map[string]struct{}

func init() {
	headerWireOrderSet = make(map[string]struct{}, len(svc_contracts.HeaderWireOrder))
	for _, k := range svc_contracts.HeaderWireOrder {
		headerWireOrderSet[strings.ToLower(k)] = struct{}{}
	}
}
