package reporting

import (
	fmt "fmt"
	strings "strings"

	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

func RequestTypeFromInt16(v int16) svc_contracts.RequestType {
	return svc_contracts.RequestType(v).Normalize()
}

func ParseUsageRequestType(value string) (svc_contracts.RequestType, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "unknown":
		return svc_contracts.RequestTypeUnknown, nil
	case "sync":
		return svc_contracts.RequestTypeSync, nil
	case "stream":
		return svc_contracts.RequestTypeStream, nil
	case "ws_v2":
		return svc_contracts.RequestTypeWSV2, nil
	case "cyber":
		return svc_contracts.RequestTypeCyberBlocked, nil
	case "live":
		return svc_contracts.RequestTypeLive, nil
	default:
		return svc_contracts.RequestTypeUnknown, fmt.Errorf("invalid request_type, allowed values: unknown, sync, stream, ws_v2, cyber, live")
	}
}
