package cognitive

import "context"

// InferenceEngine is the narrow runtime contract consumed by agents, replay
// interceptors, and simulation harnesses without coupling them to concrete
// Router internals or leaking replay hooks into production inference paths.
type InferenceEngine interface {
	InferWithContract(ctx context.Context, req InferRequest) (*InferResponse, error)
	ExecutionAvailability(profile, providerOverride string) ExecutionAvailability
}

var _ InferenceEngine = (*Router)(nil)
