package booking

import (
	"context"
	"time"

	"kaikio/internal/models"
)

// State is what the rules need to know about a booking.
type State struct {
	ID       int64
	Status   Status
	StartsAt time.Time
}

// Event is one line of a booking's history (booking_events).
type Event struct {
	BookingID int64
	Actor     Actor
	From, To  Status
	Message   string
}

// Repo is the storage the Service needs; internal/store/postgres implements it.
type Repo interface {
	// InTx runs fn with a Repo bound to one transaction; an error from fn
	// rolls it back.
	InTx(ctx context.Context, fn func(Repo) error) error
	// LockForMaster and LockByToken return the booking and hold its row
	// until the transaction ends, or ErrNotFound.
	LockForMaster(ctx context.Context, masterID, id int64) (State, error)
	LockByToken(ctx context.Context, token string) (State, error)
	// SetStatus changes the status. message replaces the note to the client
	// when the master cancels. ErrSlotTaken if the booking would overlap.
	SetStatus(ctx context.Context, id int64, to Status, message string) error
	AddEvent(ctx context.Context, e Event) error
	// Get returns the booking as the cabinet shows it.
	Get(ctx context.Context, id int64) (*models.Booking, error)
}

// Service changes bookings by the rules of this package. Every change runs
// in one transaction with the booking's row locked and leaves an Event.
type Service struct {
	Repo Repo
	// Now is the clock; time.Now when nil.
	Now func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// change applies one status change to a locked booking. Asking for the
// status it already has changes nothing and is not an error, so a double
// tap doesn't show the master an error.
func (s *Service) change(ctx context.Context, r Repo, by Actor, b State, to Status, message string) error {
	if b.Status == to {
		return nil
	}
	if err := CanChange(by, b.Status, to, b.StartsAt, s.now()); err != nil {
		return err
	}
	if err := r.SetStatus(ctx, b.ID, to, message); err != nil {
		return err
	}
	return r.AddEvent(ctx, Event{BookingID: b.ID, Actor: by, From: b.Status, To: to, Message: message})
}

// SetStatusByMaster is the master marking a booking: cancelled (with a
// message to the client), completed, no-show, or back to confirmed. It
// returns the booking after the change and the status it had before.
func (s *Service) SetStatusByMaster(ctx context.Context, masterID, id int64, to Status, message string) (*models.Booking, Status, error) {
	var from Status
	var out *models.Booking
	err := s.Repo.InTx(ctx, func(r Repo) error {
		b, err := r.LockForMaster(ctx, masterID, id)
		if err != nil {
			return err
		}
		from = b.Status
		if err := s.change(ctx, r, ByMaster, b, to, message); err != nil {
			return err
		}
		out, err = r.Get(ctx, id)
		return err
	})
	return out, from, err
}

// CancelByClient is the client cancelling from their booking page. It
// returns the booking's id and whether this call cancelled it.
func (s *Service) CancelByClient(ctx context.Context, token string) (int64, bool, error) {
	var id int64
	var changed bool
	err := s.Repo.InTx(ctx, func(r Repo) error {
		b, err := r.LockByToken(ctx, token)
		if err != nil {
			return err
		}
		id, changed = b.ID, b.Status != CancelledClient
		return s.change(ctx, r, ByClient, b, CancelledClient, "")
	})
	return id, changed, err
}
