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

func (s *Service) Ingest(ctx context.Context, req domain.IngestRequest) (domain.AssistResponse, error) {
	req.FileName = strings.TrimSpace(req.FileName)
	req.MimeType = strings.TrimSpace(req.MimeType)
	req.Content = strings.TrimSpace(req.Content)
	req.Notes = strings.TrimSpace(req.Notes)
	if req.FileName == "" || req.Content == "" {
		return domain.AssistResponse{}, domain.ErrEmptyDocument
	}
	return s.copilot.IngestDocument(ctx, req)
}
