// Package catalog is the master's services: what a client can book, for how
// long and at what price. It knows nothing about HTTP or SQL (ADR 0011);
// internal/store/postgres implements Repo.
package catalog

import (
	"context"
	"errors"
	"strings"

	"kaikio/internal/content"
	"kaikio/internal/models"
)

var (
	ErrNotFound           = errors.New("service not found")
	ErrNameRequired       = errors.New("service name required")
	ErrPriceInvalid       = errors.New("service price out of range")
	ErrDurationInvalid    = errors.New("service duration out of range")
	ErrDetailsInvalid     = errors.New("service details invalid")
	ErrTranslationInvalid = errors.New("service translation invalid")
)

// Limits of a service. Prices are whole soms for now; payments will store
// minor units (ADR 0012).
const (
	MaxPrice       = 10_000_000
	MinDurationMin = 5
	MaxDurationMin = 12 * 60
)

// Input is a service as the master writes it.
type Input struct {
	Name        string
	Description string
	// Details and Translations are left as they are on update when nil
	// (an older app that doesn't send them).
	Details      map[string]string
	Translations map[string]models.ServiceText
	Price        int
	DurationMin  int
	IsActive     bool
	SortOrder    int
}

// Clean trims the texts and checks the limits.
func (in *Input) Clean() error {
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	if in.Details != nil {
		details, ok := content.CleanBlocks(in.Details, content.ServiceBlocks)
		if !ok {
			return ErrDetailsInvalid
		}
		in.Details = details
	}
	if in.Translations != nil {
		texts, ok := content.CleanServiceTexts(in.Translations)
		if !ok {
			return ErrTranslationInvalid
		}
		in.Translations = texts
	}
	switch {
	case in.Name == "":
		return ErrNameRequired
	case in.Price < 0 || in.Price > MaxPrice:
		return ErrPriceInvalid
	case in.DurationMin < MinDurationMin || in.DurationMin > MaxDurationMin:
		return ErrDurationInvalid
	}
	return nil
}

// Repo is the storage of services; every call is scoped to one master.
// ErrNotFound when the service isn't the master's.
type Repo interface {
	List(ctx context.Context, masterID int64, onlyActive bool) ([]models.Service, error)
	Get(ctx context.Context, masterID, id int64, onlyActive bool) (*models.Service, error)
	Create(ctx context.Context, masterID int64, in Input) (*models.Service, error)
	Update(ctx context.Context, masterID, id int64, in Input) (*models.Service, error)
	// Delete removes the service; bookings keep their copy of its name,
	// price and length.
	Delete(ctx context.Context, masterID, id int64) error
}

// Service is the catalog's rules over Repo.
type Service struct {
	Repo Repo
}

// List returns the master's services in their order; onlyActive leaves out
// the hidden ones, as clients see it.
func (s *Service) List(ctx context.Context, masterID int64, onlyActive bool) ([]models.Service, error) {
	return s.Repo.List(ctx, masterID, onlyActive)
}

// Get returns one of the master's services; onlyActive treats a hidden one
// as not found, for a client booking it.
func (s *Service) Get(ctx context.Context, masterID, id int64, onlyActive bool) (*models.Service, error) {
	return s.Repo.Get(ctx, masterID, id, onlyActive)
}

func (s *Service) Create(ctx context.Context, masterID int64, in Input) (*models.Service, error) {
	if err := in.Clean(); err != nil {
		return nil, err
	}
	if in.Details == nil {
		in.Details = map[string]string{}
	}
	if in.Translations == nil {
		in.Translations = map[string]models.ServiceText{}
	}
	return s.Repo.Create(ctx, masterID, in)
}

func (s *Service) Update(ctx context.Context, masterID, id int64, in Input) (*models.Service, error) {
	if err := in.Clean(); err != nil {
		return nil, err
	}
	return s.Repo.Update(ctx, masterID, id, in)
}

func (s *Service) Delete(ctx context.Context, masterID, id int64) error {
	return s.Repo.Delete(ctx, masterID, id)
}
