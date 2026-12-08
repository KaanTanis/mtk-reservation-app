package booking

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrNotFound      = errors.New("rezervasyon bulunamadı")
	ErrEventNotFound = errors.New("organizasyon bulunamadı")
	ErrEventNotEmpty = errors.New("organizasyonda kayıt var")
)

// ValidationError maps JSON field names to Turkish messages.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string {
	parts := make([]string, 0, len(e.Fields))
	for k, v := range e.Fields {
		parts = append(parts, k+": "+v)
	}
	return "geçersiz alanlar: " + strings.Join(parts, "; ")
}

type fieldErrors map[string]string

func (f fieldErrors) add(field, msg string) {
	if _, exists := f[field]; !exists {
		f[field] = msg
	}
}

func (f fieldErrors) err() error {
	if len(f) == 0 {
		return nil
	}
	return &ValidationError{Fields: f}
}

// ConflictError: a requested table already belongs to another booking of the event.
type ConflictError struct {
	TableIDs   []int64
	TableCodes []string
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("masa %s bu organizasyonda dolu", strings.Join(e.TableCodes, ", "))
}

// CapacityError: the tables seat fewer people than the party and no reason was given.
// Sending capacity_override_reason accepts the shortfall.
type CapacityError struct {
	Capacity  int64
	PartySize int64
}

func (e *CapacityError) Error() string {
	return fmt.Sprintf("seçilen masalar %d kişilik, kayıt %d kişi", e.Capacity, e.PartySize)
}

type TransitionError struct {
	From, To Status
}

func (e *TransitionError) Error() string {
	return fmt.Sprintf("durum %s → %s olarak değiştirilemez", e.From, e.To)
}
