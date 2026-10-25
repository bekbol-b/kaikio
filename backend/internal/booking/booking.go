// Package booking holds the rules of a booking: who may change its status
// and when. It knows nothing about HTTP or SQL (ADR 0011); handlers call the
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
