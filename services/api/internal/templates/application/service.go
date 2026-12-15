package application

import (
	"context"
	"strings"
	"time"

	"github.com/accountings-pro/api/internal/templates/domain"
)

type CreateTemplateInput struct {
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Category    domain.Category `json:"category"`
	Tier        domain.PlanTier `json:"tier"`
	Format      string          `json:"format"`
}

type UpdateTemplateInput struct {
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Category    domain.Category `json:"category"`
	Tier        domain.PlanTier `json:"tier"`
	Format      string          `json:"format"`
}

type Service struct {
	repo  TemplateRepository
	ids   IDGenerator
	clock func() time.Time
}

func NewService(repo TemplateRepository, ids IDGenerator, clock func() time.Time) *Service {
	if clock == nil {
		clock = time.Now
	}
	return &Service{
		repo:  repo,
		ids:   ids,
		clock: clock,
	}
}

func (s *Service) ListTemplates(ctx context.Context, category domain.Category) ([]domain.Template, error) {
	if category != "" && !domain.IsValidCategory(category) {
		return nil, domain.ErrInvalidCategory
	}
	return s.repo.List(ctx, category)
}

func (s *Service) CreateTemplate(ctx context.Context, input CreateTemplateInput) (domain.Template, error) {
	tpl, err := domain.NewTemplate(
		s.ids.NewID(),
		input.Title,
		input.Description,
		input.Category,
		input.Tier,
		input.Format,
		s.clock(),
	)
	if err != nil {
		return domain.Template{}, err
	}
	if err := s.repo.Save(ctx, tpl); err != nil {
		return domain.Template{}, err
	}
	return tpl, nil
}

func (s *Service) GetTemplate(ctx context.Context, id string) (domain.Template, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.Template{}, domain.ErrNotFound
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) UpdateTemplate(ctx context.Context, id string, input UpdateTemplateInput) (domain.Template, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.Template{}, domain.ErrNotFound
	}
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return domain.Template{}, err
	}
	updated, err := domain.NewTemplate(
		existing.ID,
		input.Title,
		input.Description,
		input.Category,
		input.Tier,
		input.Format,
		existing.CreatedAt,
	)
	if err != nil {
		return domain.Template{}, err
	}
	if err := s.repo.Update(ctx, updated); err != nil {
		return domain.Template{}, err
	}
	return updated, nil
}

func (s *Service) DeleteTemplate(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.ErrNotFound
	}
	return s.repo.Delete(ctx, id)
}
