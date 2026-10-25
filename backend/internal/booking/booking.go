// Package booking holds the rules of a booking: who may create, move or
// change it, and when. It knows nothing about HTTP or SQL (ADR 0011); handlers call the
// Service, and internal/store/postgres implements Repo.
package booking

import (
	"errors"
	"time"
)

// Status of a booking. Only confirmed bookings hold their time
// (bookings_no_overlap in the database).
type Status string

const (
	Confirmed       Status = "confirmed"
	CancelledClient Status = "cancelled_client"
	CancelledMaster Status = "cancelled_master"
	Completed       Status = "completed"
	NoShow          Status = "no_show"
)

// Actor is who makes a change.
type Actor string

const (
	ByMaster Actor = "master"
	ByClient Actor = "client"
)

var (
	ErrNotFound = errors.New("booking not found")
	// ErrTransition: this actor can't move the booking from its status to
	// the requested one, or not at this time (see transitions).
	ErrTransition = errors.New("status change not allowed")
	// ErrSlotTaken: the change would make the booking overlap another
	// confirmed one (bookings_no_overlap).
	ErrSlotTaken = errors.New("slot taken")
)

// When a transition is allowed, relative to the booking's start.
type When int

const (
	Anytime When = iota
	BeforeStart
	AfterStart
)

type transition struct {
	from, to Status
	by       Actor
	when     When
}

// transitions is every status change there is. Anything not listed is
// refused with ErrTransition. Moving a booking in time is not a status
// change and has its own rules.
var transitions = []transition{
	// The master can't make it, before or after the time (a late cancel).
	{Confirmed, CancelledMaster, ByMaster, Anytime},
	// How the visit went, once it has started.
	{Confirmed, Completed, ByMaster, AfterStart},
	{Confirmed, NoShow, ByMaster, AfterStart},
	// "Undo" for a mark made by mistake.
	{Completed, Confirmed, ByMaster, AfterStart},
	{NoShow, Confirmed, ByMaster, AfterStart},
	// The client cancels from their booking page until it starts.
	{Confirmed, CancelledClient, ByClient, BeforeStart},
	// The master cancelled; the client picks a new time instead
	// (RescheduleByClient), which brings the booking back.
	{CancelledMaster, Confirmed, ByClient, Anytime},
}

// CanChange reports whether by may change a booking that starts at
// startsAt from one status to another at now.
func CanChange(by Actor, from, to Status, startsAt, now time.Time) error {
	for _, t := range transitions {
		if t.by != by || t.from != from || t.to != to {
			continue
		}
		switch {
		case t.when == BeforeStart && !now.Before(startsAt),
			t.when == AfterStart && now.Before(startsAt):
			return ErrTransition
		}
		return nil
	}
	return ErrTransition
}

// CanMove reports whether by may move a booking with this status to
// another time. The master moves any confirmed booking (the client then
// accepts or picks another time). The client moves their booking until it
// starts, and may pick a new time for one the master cancelled.
func CanMove(by Actor, status Status, startsAt, now time.Time) error {
	switch {
	case status == Confirmed && by == ByMaster,
		status == Confirmed && by == ByClient && now.Before(startsAt):
		return nil
	case status != Confirmed && by == ByClient:
		return CanChange(by, status, Confirmed, startsAt, now)
	}
	return ErrTransition
}
