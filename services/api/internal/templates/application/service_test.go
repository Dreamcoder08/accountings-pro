package application_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/accountings-pro/api/internal/templates/application"
	"github.com/accountings-pro/api/internal/templates/domain"
)

type stubTemplateRepo struct {
	saved []domain.Template
	err   error
}

func (r *stubTemplateRepo) List(_ context.Context, _ domain.Category) ([]domain.Template, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.saved, nil
}

func (r *stubTemplateRepo) GetByID(_ context.Context, id string) (domain.Template, error) {
	if r.err != nil {
		return domain.Template{}, r.err
	}
	for _, tpl := range r.saved {
		if tpl.ID == id {
			return tpl, nil
		}
	}
	return domain.Template{}, domain.ErrNotFound
}

func (r *stubTemplateRepo) Save(_ context.Context, tpl domain.Template) error {
	if r.err != nil {
		return r.err
	}
	r.saved = append(r.saved, tpl)
	return nil
}

func (r *stubTemplateRepo) Update(_ context.Context, tpl domain.Template) error {
	if r.err != nil {
		return r.err
	}
	for i := range r.saved {
		if r.saved[i].ID == tpl.ID {
			r.saved[i] = tpl
			return nil
		}
	}
	return domain.ErrNotFound
}

func (r *stubTemplateRepo) Delete(_ context.Context, id string) error {
	if r.err != nil {
		return r.err
	}
	for i := range r.saved {
		if r.saved[i].ID == id {
			r.saved = slices.Delete(r.saved, i, i+1)
			return nil
		}
	}
	return domain.ErrNotFound
}

type stubIDGen struct{ id string }

func (g stubIDGen) NewID() string { return g.id }

func TestTemplatesService(t *testing.T) {
	fixedTime := func() time.Time {
		return time.Date(2026, time.December, 10, 8, 0, 0, 0, time.UTC)
	}

	t.Run("persists valid template through repository port", func(t *testing.T) {
		repo := &stubTemplateRepo{}
		svc := application.NewService(repo, stubIDGen{id: "tpl-99"}, fixedTime)

		got, err := svc.CreateTemplate(context.Background(), application.CreateTemplateInput{
			Title:       "Tax Audit Pack",
			Description: "Quarterly tax audit checklist",
			Category:    domain.CategoryAudit,
			Tier:        domain.TierPremium,
			Format:      "XLSX",
		})
		if err != nil {
			t.Fatalf("CreateTemplate() unexpected error: %v", err)
		}
		if got.ID != "tpl-99" || len(repo.saved) != 1 {
			t.Fatalf("expected 1 saved template with id tpl-99, got %+v (saved=%d)", got, len(repo.saved))
		}
	})

	t.Run("propagates repository persistence error", func(t *testing.T) {
		wantErr := errors.New("db unavailable")
		repo := &stubTemplateRepo{err: wantErr}
		svc := application.NewService(repo, stubIDGen{id: "tpl-100"}, fixedTime)

		_, err := svc.CreateTemplate(context.Background(), application.CreateTemplateInput{
			Title:       "Tax Audit Pack",
			Description: "Quarterly tax audit checklist",
			Category:    domain.CategoryAudit,
			Tier:        domain.TierBasic,
			Format:      "xlsx",
		})
		if !errors.Is(err, wantErr) {
			t.Fatalf("CreateTemplate() error = %v, want %v", err, wantErr)
		}
	})

	t.Run("gets, updates, and deletes templates preserving createdAt", func(t *testing.T) {
		createdAt := time.Date(2026, time.December, 1, 10, 0, 0, 0, time.UTC)
		repo := &stubTemplateRepo{
			saved: []domain.Template{
				{
					ID:          "tpl-1",
					Title:       "Initial Title",
					Description: "Initial description",
					Category:    domain.CategoryBalance,
					Tier:        domain.TierBasic,
					Format:      "xlsx",
					CreatedAt:   createdAt,
				},
			},
		}
		svc := application.NewService(repo, stubIDGen{id: "tpl-unused"}, fixedTime)

		got, err := svc.GetTemplate(context.Background(), "tpl-1")
		if err != nil || got.Title != "Initial Title" {
			t.Fatalf("GetTemplate() = %+v, err=%v", got, err)
		}

		updated, err := svc.UpdateTemplate(context.Background(), "tpl-1", application.UpdateTemplateInput{
			Title:       "Updated Balance Workbook",
			Description: "Revised IFRS workbook",
			Category:    domain.CategoryBalance,
			Tier:        domain.TierPro,
			Format:      "CSV",
		})
		if err != nil {
			t.Fatalf("UpdateTemplate() unexpected error: %v", err)
		}
		if updated.Title != "Updated Balance Workbook" || updated.Format != "csv" || !updated.CreatedAt.Equal(createdAt) {
			t.Fatalf("unexpected updated template: %+v", updated)
		}

		if err := svc.DeleteTemplate(context.Background(), "tpl-1"); err != nil {
			t.Fatalf("DeleteTemplate() unexpected error: %v", err)
		}
		if _, err := svc.GetTemplate(context.Background(), "tpl-1"); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("GetTemplate() after delete error = %v, want ErrNotFound", err)
		}
	})

	t.Run("returns ErrNotFound for missing template operations", func(t *testing.T) {
		cases := []struct {
			name string
			run  func(svc *application.Service) error
		}{
			{
				name: "get missing",
				run: func(svc *application.Service) error {
					_, err := svc.GetTemplate(context.Background(), "tpl-missing")
					return err
				},
			},
			{
				name: "update missing",
				run: func(svc *application.Service) error {
					_, err := svc.UpdateTemplate(context.Background(), "tpl-missing", application.UpdateTemplateInput{
						Title:       "Valid",
						Description: "Valid",
						Category:    domain.CategoryTax,
						Tier:        domain.TierBasic,
						Format:      "xlsx",
					})
					return err
				},
			},
			{
				name: "delete missing",
				run: func(svc *application.Service) error {
					return svc.DeleteTemplate(context.Background(), "tpl-missing")
				},
			},
		}

		for _, tt := range cases {
			t.Run(tt.name, func(t *testing.T) {
				svc := application.NewService(&stubTemplateRepo{}, stubIDGen{id: "tpl-x"}, fixedTime)
				if err := tt.run(svc); !errors.Is(err, domain.ErrNotFound) {
					t.Fatalf("got error %v, want ErrNotFound", err)
				}
			})
		}
	})
}
