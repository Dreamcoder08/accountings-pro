package application

import (
	"context"

	"github.com/accountings-pro/api/internal/templates/domain"
)

// TemplateRepository is the outbound persistence port for accounting templates.
type TemplateRepository interface {
	List(ctx context.Context, category domain.Category) ([]domain.Template, error)
	GetByID(ctx context.Context, id string) (domain.Template, error)
	Save(ctx context.Context, tpl domain.Template) error
	Update(ctx context.Context, tpl domain.Template) error
	Delete(ctx context.Context, id string) error
}

// IDGenerator abstracts identifier generation to keep use cases deterministic in tests.
type IDGenerator interface {
	NewID() string
}
