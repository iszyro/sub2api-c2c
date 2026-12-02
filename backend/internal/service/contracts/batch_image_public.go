package contracts

const (
	DefaultBatchImageMaxItems           = 200
	DefaultBatchImageMaxOutputImages    = 200
	DefaultBatchImageMaxOutputCount     = 4
	DefaultBatchImageMaxPromptChars     = 8000
	DefaultBatchImageResponseMime       = "image/png"
	DefaultBatchImageImageSize          = "1K"
	DefaultBatchImageDiscountMultiplier = 0.5
	DefaultBatchImageHoldMultiplier     = 0.6
	MaxBatchImagePublicErrorChars       = 500
	MaxBatchImageReferenceImageBytes    = 10 * 1024 * 1024
	DefaultBatchImageMaxReferenceImages = 1000
	DefaultBatchImageMaxReferenceBytes  = 128 * 1024 * 1024
)
