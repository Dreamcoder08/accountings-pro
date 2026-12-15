package goengine

import (
	"context"

	"github.com/accountings-pro/api/internal/ledger/domain"
)

const EngineName = "go-native-v1"

// Validator is the Phase 1 pure-Go implementation of LedgerValidatorPort.
type Validator struct{}

func NewValidator() *Validator {
	return &Validator{}
}

func (v *Validator) Validate(_ context.Context, entry domain.JournalEntry) (domain.ValidationResult, error) {
	return domain.ValidateDoubleEntry(entry, EngineName), nil
}
