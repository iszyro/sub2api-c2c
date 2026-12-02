package contracts

const (
	// AliyunCaptchaRegionCN 中国内地；AliyunCaptchaRegionSGP 新加坡。
	// 该值同时下发给前端 AliyunCaptchaConfig.region，两端必须一致。
	AliyunCaptchaRegionCN  = "cn"
	AliyunCaptchaRegionSGP = "sgp"

	AliyunCaptchaEndpointCN  = "captcha.cn-shanghai.aliyuncs.com"
	AliyunCaptchaEndpointSGP = "captcha.ap-southeast-1.aliyuncs.com"
)
