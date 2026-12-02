package settings

import (
	svc_contracts "github.com/Wei-Shaw/sub2api/internal/service/contracts"
)

// normalizeAliyunCaptchaRegion 非法值一律视为中国内地
func normalizeAliyunCaptchaRegion(value string) string {
	if value == svc_contracts.AliyunCaptchaRegionSGP {
		return svc_contracts.AliyunCaptchaRegionSGP
	}
	return svc_contracts.AliyunCaptchaRegionCN
}
