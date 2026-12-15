package application

import (
	"context"
	"strings"
	"time"

	"github.com/accountings-pro/api/internal/exceptions/domain"
)

type Service struct {
	repo    ExceptionRepository
	entries ExistingEntryReader
	ids     IDGenerator
	clock   func() time.Time
}

func NewService(
	repo ExceptionRepository,
	entries ExistingEntryReader,
	ids IDGenerator,
	clock func() time.Time,
) *Service {
	if clock == nil {
		clock = time.Now
	}
	return &Service{
		repo:    repo,
		entries: entries,
		ids:     ids,
		clock:   clock,
	}
}

func (s *Service) ListExceptions(ctx context.Context, statusFilter string) ([]domain.AccountingException, error) {
	normalized := strings.ToLower(strings.TrimSpace(statusFilter))
	if !domain.IsValidStatusFilter(normalized) {
		return nil, domain.ErrInvalidStatusFilter
	}
	return s.repo.List(ctx, normalized)
}

func (s *Service) ResolveException(ctx context.Context, id string, action domain.ResolveAction, note string) (domain.AccountingException, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.AccountingException{}, domain.ErrExceptionNotFound
	}

	normalizedAction := domain.ResolveAction(strings.ToLower(strings.TrimSpace(string(action))))
	var targetStatus domain.ExceptionStatus
	switch normalizedAction {
	case domain.ActionApprove:
		targetStatus = domain.StatusApproved
	case domain.ActionDismiss:
		targetStatus = domain.StatusDismissed
	default:
		return domain.AccountingException{}, domain.ErrInvalidAction
	}

	ex, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return domain.AccountingException{}, err
	}
	if ex.Status != domain.StatusOpen {
		return domain.AccountingException{}, domain.ErrAlreadyResolved
	}

	resolvedAt := s.clock().UTC()
	ex.Status = targetStatus
	ex.ResolutionNote = strings.TrimSpace(note)
	ex.ResolvedAt = &resolvedAt

	if err := s.repo.Update(ctx, ex); err != nil {
		return domain.AccountingException{}, err
	}
	return ex, nil
}

func (s *Service) EvaluateEntry(ctx context.Context, entry domain.EntrySnapshot) error {
	var existing []domain.EntrySnapshot
	if s.entries != nil {
		list, err := s.entries.ListSnapshots(ctx)
		if err != nil {
			return err
		}
		existing = list
	}

	created := domain.EvaluateEntry(entry, existing, s.ids.NewID, s.clock().UTC())
	for _, ex := range created {
		if err := s.repo.Save(ctx, ex); err != nil {
			return err
		}
	}
	return nil
}
