package application

import (
	"context"

	"github.com/accountings-pro/api/internal/copilot/domain"
)

// CopilotPort abstracts the accounting intelligence engine.
// Phase 1 uses a deterministic rule engine; Phase 2 can plug in an LLM provider
// behind the exact same port without changing HTTP or domain layers.
type CopilotPort interface {
	Assist(ctx context.Context, prompt string) (domain.AssistResponse, error)
}
