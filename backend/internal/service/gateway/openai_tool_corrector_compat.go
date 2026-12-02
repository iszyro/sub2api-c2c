package gateway

import (
	toolcorrector "github.com/Wei-Shaw/sub2api/internal/service/toolcorrector"
)

type ToolCorrectionStats = toolcorrector.ToolCorrectionStats

type CodexToolCorrector = toolcorrector.CodexToolCorrector

func NewCodexToolCorrector() *CodexToolCorrector { return toolcorrector.NewCodexToolCorrector() }

func CorrectToolName(name string) (string, bool) { return toolcorrector.CorrectToolName(name) }

func GetToolNameMapping() map[string]string { return toolcorrector.GetToolNameMapping() }
