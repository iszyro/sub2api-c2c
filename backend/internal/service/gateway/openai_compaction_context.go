package gateway

import (
	context "context"
)

type OpenAIForwardModelContextKey struct{}

type OpenAIForwardModel struct {
	model                  string
	useCompactModelMapping bool
}

// WithOpenAIForwardModel records the model present in the forwarded request
// body after channel mapping and whether the legacy /responses/compact-only
// model mapping applies. Native remote compaction v2 keeps this false, so
// channel restriction checks follow the same model chain used by Forward.
func WithOpenAIForwardModel(ctx context.Context, forwardModel string, useCompactModelMapping bool) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, OpenAIForwardModelContextKey{}, OpenAIForwardModel{
		model:                  forwardModel,
		useCompactModelMapping: useCompactModelMapping,
	})
}

func openAIForwardModelFromContext(ctx context.Context) (OpenAIForwardModel, bool) {
	if ctx == nil {
		return OpenAIForwardModel{}, false
	}
	forwardModel, ok := ctx.Value(OpenAIForwardModelContextKey{}).(OpenAIForwardModel)
	return forwardModel, ok
}
