package application

import (
	"context"
	"strings"

	"github.com/accountings-pro/api/internal/copilot/domain"
)

type Service struct {
	copilot CopilotPort
}

func NewService(copilot CopilotPort) *Service {
	return &Service{copilot: copilot}
}

func (s *Service) Assist(ctx context.Context, req domain.AssistRequest) (domain.AssistResponse, error) {
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		return domain.AssistResponse{}, domain.ErrEmptyPrompt
	}
	return s.copilot.Assist(ctx, prompt)
}
