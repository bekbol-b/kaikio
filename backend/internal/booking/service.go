package booking

import (
	"context"
	"time"

	"kaikio/internal/models"
)

// State is what the rules need to know about a booking.
type State struct {
	ID          int64
	MasterID    int64
	Status      Status
	StartsAt    time.Time
	DurationMin int
	// MovedFrom is the time the client chose, while the master's move
	// waits for the client's answer.
	MovedFrom *time.Time
}

// Kind of a history event.
type Kind string

const (
	KindCreated  Kind = "created"
	KindStatus   Kind = "status"
	KindMoved    Kind = "moved"
	KindAccepted Kind = "accepted" // the client agreed to the master's move
)

// Event is one line of a booking's history (booking_events).
type Event struct {
	BookingID int64
	Kind      Kind
	Actor     Actor
	From, To  Status
	// The start before and after a move; zero for other kinds.
	FromStartsAt, ToStartsAt time.Time
	Message                  string
}

// New is a booking to create. The service's name, price and length are
// copied into it, so it keeps them when the master edits the service.
type New struct {
	MasterID     int64
	ServiceID    int64
	ServiceName  string
	Price        int
	DurationMin  int
	ClientName   string
	ClientPhone  string
	ClientNote   string
	ClientLocale string
	StartsAt     time.Time
	Source       string // models.SourceOnline or models.SourceManual
	// Token is the secret of the client's booking page.
	Token string
	// TelegramChatID gets the reminders, when the client is signed in.
	TelegramChatID *int64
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
	// Insert adds a confirmed booking. ErrSlotTaken if it would overlap
	// another one; so do SetStatus, MoveByMaster and RescheduleByClient.
	Insert(ctx context.Context, b New) (int64, error)
	// SetStatus changes the status. message replaces the note to the client
	// when the master cancels.
	SetStatus(ctx context.Context, id int64, to Status, message string) error
	// MoveByMaster moves the booking and keeps the time the client chose
	// until they answer; RescheduleByClient moves it, confirms it and
	// clears what the master asked. Both send the reminders again.
	MoveByMaster(ctx context.Context, id int64, startsAt, endsAt time.Time, message string) error
	RescheduleByClient(ctx context.Context, id int64, startsAt, endsAt time.Time) error
	// AcceptMove clears MovedFrom.
	AcceptMove(ctx context.Context, id int64) error
	AddEvent(ctx context.Context, e Event) error
	// Get returns the booking as the cabinet shows it.
	Get(ctx context.Context, id int64) (*models.Booking, error)
}

// Slots tells whether a client may book a time: inside the master's working
// hours, free, not too soon and not too far ahead. except is a booking to
// leave out, the one being moved.
type Slots interface {
	Fits(ctx context.Context, masterID int64, durationMin int, startsAt time.Time, except int64) (bool, error)
}

// Service changes bookings by the rules of this package. Every change runs
// in one transaction with the booking's row locked and leaves an Event.
type Service struct {
	Repo  Repo
	Slots Slots
	// Now is the clock; time.Now when nil.
	Now func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Create adds a booking. A client's time must be a free slot by the
// master's schedule (ErrSlotTaken otherwise); the master may book any time
// that doesn't overlap another booking.
func (s *Service) Create(ctx context.Context, by Actor, b New) (*models.Booking, error) {
	if by == ByClient {
		ok, err := s.Slots.Fits(ctx, b.MasterID, b.DurationMin, b.StartsAt, 0)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrSlotTaken
		}
	}
	var out *models.Booking
	err := s.Repo.InTx(ctx, func(r Repo) error {
		id, err := r.Insert(ctx, b)
		if err != nil {
			return err
		}
		err = r.AddEvent(ctx, Event{BookingID: id, Kind: KindCreated, Actor: by, From: Confirmed, To: Confirmed,
			ToStartsAt: b.StartsAt})
		if err != nil {
			return err
		}
		out, err = r.Get(ctx, id)
		return err
	})
	return out, err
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
	return r.AddEvent(ctx, Event{BookingID: b.ID, Kind: KindStatus, Actor: by, From: b.Status, To: to, Message: message})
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

// MoveByMaster moves a confirmed booking to startsAt, for when the master
// can't make it. Working hours are not checked, as for a booking the master
// adds by hand. It returns the booking after the move and its old start.
func (s *Service) MoveByMaster(ctx context.Context, masterID, id int64, startsAt time.Time, message string) (*models.Booking, time.Time, error) {
	var old time.Time
	var out *models.Booking
	err := s.Repo.InTx(ctx, func(r Repo) error {
		b, err := r.LockForMaster(ctx, masterID, id)
		if err != nil {
			return err
		}
		old = b.StartsAt
		if err := CanMove(ByMaster, b.Status, b.StartsAt, s.now()); err != nil {
			return err
		}
		if err := r.MoveByMaster(ctx, id, startsAt, b.endsAt(startsAt), message); err != nil {
			return err
		}
		err = r.AddEvent(ctx, Event{BookingID: id, Kind: KindMoved, Actor: ByMaster, From: b.Status, To: b.Status,
			FromStartsAt: b.StartsAt, ToStartsAt: startsAt, Message: message})
		if err != nil {
			return err
		}
		out, err = r.Get(ctx, id)
		return err
	})
	return out, old, err
}

// RescheduleByClient moves the client's booking to a free slot at startsAt.
// It also brings back a booking the master cancelled. It returns the
// booking's id and its old start.
func (s *Service) RescheduleByClient(ctx context.Context, token string, startsAt time.Time) (int64, time.Time, error) {
	var id int64
	var old time.Time
	err := s.Repo.InTx(ctx, func(r Repo) error {
		b, err := r.LockByToken(ctx, token)
		if err != nil {
			return err
		}
		id, old = b.ID, b.StartsAt
		if err := CanMove(ByClient, b.Status, b.StartsAt, s.now()); err != nil {
			return err
		}
		ok, err := s.Slots.Fits(ctx, b.MasterID, b.DurationMin, startsAt, b.ID)
		if err != nil {
			return err
		}
		if !ok {
			return ErrSlotTaken
		}
		if err := r.RescheduleByClient(ctx, id, startsAt, b.endsAt(startsAt)); err != nil {
			return err
		}
		return r.AddEvent(ctx, Event{BookingID: id, Kind: KindMoved, Actor: ByClient, From: b.Status, To: Confirmed,
			FromStartsAt: b.StartsAt, ToStartsAt: startsAt})
	})
	return id, old, err
}

// AcceptByClient is the client agreeing to the time the master moved their
// booking to. It returns the booking's id and whether there was a move to
// accept; with none it changes nothing.
func (s *Service) AcceptByClient(ctx context.Context, token string) (int64, bool, error) {
	var id int64
	var changed bool
	err := s.Repo.InTx(ctx, func(r Repo) error {
		b, err := r.LockByToken(ctx, token)
		if err != nil {
			return err
		}
		id = b.ID
		if b.Status != Confirmed || b.MovedFrom == nil {
			return nil
		}
		changed = true
		if err := r.AcceptMove(ctx, id); err != nil {
			return err
		}
		return r.AddEvent(ctx, Event{BookingID: id, Kind: KindAccepted, Actor: ByClient, From: b.Status, To: b.Status})
	})
	return id, changed, err
}

func (b State) endsAt(startsAt time.Time) time.Time {
	return startsAt.Add(time.Duration(b.DurationMin) * time.Minute)
}
