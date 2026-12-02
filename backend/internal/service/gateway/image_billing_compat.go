package gateway

import (
	imagebilling "github.com/Wei-Shaw/sub2api/internal/service/imagebilling"
)

const ImageSizeSourceOutput = imagebilling.ImageSizeSourceOutput

const ImageSizeSourceInput = imagebilling.ImageSizeSourceInput

const ImageSizeSourceDefault = imagebilling.ImageSizeSourceDefault

const ImageSizeSourceLegacy = imagebilling.ImageSizeSourceLegacy

type ImageBillingSizeResolution = imagebilling.ImageBillingSizeResolution

func ClassifyImageBillingTier(size string) (string, bool) {
	return imagebilling.ClassifyImageBillingTier(size)
}

func NormalizeImageBillingTierOrDefault(size string) string {
	return imagebilling.NormalizeImageBillingTierOrDefault(size)
}

func ResolveImageBillingSize(inputSize string, outputSizes []string) ImageBillingSizeResolution {
	return imagebilling.ResolveImageBillingSize(inputSize, outputSizes)
}

func applyImageBillingResolution(
	billingSize *string,
	inputSize *string,
	outputSize *string,
	source *string,
	breakdown *map[string]int,
	resolved ImageBillingSizeResolution,
) {
	imagebilling.ApplyImageBillingResolution(billingSize, inputSize, outputSize, source, breakdown, resolved)
}

func parseImageBillingDimensions(size string) (int, int, bool) {
	return imagebilling.ParseImageBillingDimensions(size)
}

func SortedImageBillingBreakdownKeys(breakdown map[string]int) []string {
	return imagebilling.SortedImageBillingBreakdownKeys(breakdown)
}
