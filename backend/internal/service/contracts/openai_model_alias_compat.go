package contracts

import (
	modelname "github.com/Wei-Shaw/sub2api/internal/service/modelname"
)

func IsGPTImageGenerationModel(model string) bool { return modelname.IsGPTImageGenerationModel(model) }

func IsGrokImageGenerationModel(model string) bool {
	return modelname.IsGrokImageGenerationModel(model)
}
