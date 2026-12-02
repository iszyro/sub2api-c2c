package contracts

const (
	// TencentCaptchaRegionCN 中国站（cloud.tencent.com）；TencentCaptchaRegionINTL 国际站（tencentcloud.com）。
	// 该值同时决定前端加载的 SDK 脚本与服务端校验接入点，两端必须一致：
	// 国际站 CaptchaAppId 配国内站 SDK 会被腾讯直接判为「appid 所属地域与实际使用地域不符」。
	TencentCaptchaRegionCN   = "cn"
	TencentCaptchaRegionINTL = "intl"

	TencentCaptchaEndpointCN   = "captcha.tencentcloudapi.com"
	TencentCaptchaEndpointINTL = "captcha.intl.tencentcloudapi.com"
)

// normalizeTencentCaptchaRegion 非法值一律视为中国站
func NormalizeTencentCaptchaRegion(value string) string {
	if value == TencentCaptchaRegionINTL {
		return TencentCaptchaRegionINTL
	}
	return TencentCaptchaRegionCN
}
