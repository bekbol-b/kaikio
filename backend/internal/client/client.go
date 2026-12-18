// Package client is a business's clients: who they are, how often they come
// and the master's private note (ADR 0013). No HTTP or SQL here (ADR 0011);
// internal/store/postgres implements Repo.
package client

import (
	"context"
	"errors"
	"strings"
	"time"

	"kaikio/internal/models"
)

var (
	ErrNotFound    = errors.New("client not found")
	ErrNoteTooLong = errors.New("client note too long")
)

// MaxNote is the longest note, in characters.
const MaxNote = 2000

// Client is one client of a master with their booking counts. A booking
// counts as a visit when it was marked completed, or when it is in the past
// and still confirmed (the master didn't mark it either way).
type Client struct {
	Phone     string     `json:"phone"`
	Name      string     `json:"name"` // from the latest booking
	Bookings  int        `json:"bookings"`
	Visits    int        `json:"visits"`
	NoShows   int        `json:"no_shows"`
	Spent     int        `json:"spent"`
	FirstAt   time.Time  `json:"first_at"`
	LastVisit *time.Time `json:"last_visit"`
	NextAt    *time.Time `json:"next_at"`
	Note      string     `json:"note"`
}

// Repo is the storage of clients; every call is scoped to one master.
type Repo interface {
	// List returns the clients with at least one booking, the one with the
	// latest booking first.
	List(ctx context.Context, masterID int64) ([]Client, error)
	// Get returns one client and their bookings, newest first; ErrNotFound
	// when the master has no booking with that phone.
	Get(ctx context.Context, masterID int64, phone string) (*Client, []models.Booking, error)
	// SetNote returns ErrNotFound when the master has no such client.
	SetNote(ctx context.Context, masterID int64, phone, note string) error
}

type Service struct {
	Repo Repo
}

func (s *Service) List(ctx context.Context, masterID int64) ([]Client, error) {
	return s.Repo.List(ctx, masterID)
}

func (s *Service) Get(ctx context.Context, masterID int64, phone string) (*Client, []models.Booking, error) {
	return s.Repo.Get(ctx, masterID, phone)
}

// SetNote saves the master's private note about a client, trimmed.
func (s *Service) SetNote(ctx context.Context, masterID int64, phone, note string) (string, error) {
	note = strings.TrimSpace(note)
	if len([]rune(note)) > MaxNote {
		return "", ErrNoteTooLong
	}
	if err := s.Repo.SetNote(ctx, masterID, phone, note); err != nil {
		return "", err
	}
	return note, nil
}
