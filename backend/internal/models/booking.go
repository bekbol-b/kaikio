package models

import "time"

type Master struct {
	ID          int64  `json:"id"`
	UserID      int64  `json:"-"`
	Slug        string `json:"slug"`
	DisplayName string `json:"display_name"`
	Bio         string `json:"bio"`
	// About holds the optional "about" blocks: experience, education, materials.
	About map[string]string `json:"about"`
	// Translations of Bio and About by language (ky, ru, en).
	Translations       map[string]MasterText `json:"translations"`
	Phone              string                `json:"phone"`
	Address            string                `json:"address"`
	Timezone           string                `json:"timezone"`
	Locale             string                `json:"locale"`
	SlotStepMin        int                   `json:"slot_step_min"`
	BookingHorizonDays int                   `json:"booking_horizon_days"`
	MinNoticeMin       int                   `json:"min_notice_min"`
	IsPublished        bool                  `json:"is_published"`
	Instagram          string                `json:"instagram"`
	// The schedule template and shift cycle come with GET /api/master/schedule.
	ScheduleTemplate string     `json:"-"`
	CycleOn          *int       `json:"-"`
	CycleOff         *int       `json:"-"`
	CycleStart       *time.Time `json:"-"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type Service struct {
	ID          int64  `json:"id"`
	MasterID    int64  `json:"-"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// Details holds the optional description blocks: includes, for_whom,
	// lasts, prepare, aftercare.
	Details map[string]string `json:"details"`
	// Translations of the texts above by language (ky, ru, en).
	Translations map[string]ServiceText `json:"translations"`
	Price        int                    `json:"price"`
	DurationMin  int                    `json:"duration_min"`
	IsActive     bool                   `json:"is_active"`
	SortOrder    int                    `json:"sort_order"`
}

// MasterText is the master's texts in one more language; empty fields fall
// back to the main text.
type MasterText struct {
	Bio   string            `json:"bio,omitempty"`
	About map[string]string `json:"about,omitempty"`
}

// ServiceText is a service's texts in one more language; empty fields fall
// back to the main text.
type ServiceText struct {
	Name        string            `json:"name,omitempty"`
	Description string            `json:"description,omitempty"`
	Details     map[string]string `json:"details,omitempty"`
}

// WorkingHours is one weekly interval; times are "HH:MM" in the master's timezone.
type WorkingHours struct {
	Weekday int    `json:"weekday"`
	Start   string `json:"start"`
	End     string `json:"end"`
}

type TimeOff struct {
	ID       int64     `json:"id"`
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
	Reason   string    `json:"reason"`
}

type Booking struct {
	ID           int64     `json:"id"`
	ServiceID    *int64    `json:"service_id"`
	ServiceName  string    `json:"service_name"`
	Price        int       `json:"price"`
	DurationMin  int       `json:"duration_min"`
	ClientName   string    `json:"client_name"`
	ClientPhone  string    `json:"client_phone"`
	ClientNote   string    `json:"client_note"`
	ClientLocale string    `json:"client_locale"`
	StartsAt     time.Time `json:"starts_at"`
	EndsAt       time.Time `json:"ends_at"`
	Status       string    `json:"status"`
	Source       string    `json:"source"` // "online" or "manual"
	CreatedAt    time.Time `json:"created_at"`
	// What the master wrote to the client when moving or cancelling, and the
	// start time before the move until the client answers it.
	MasterMessage string     `json:"master_message"`
	MovedFrom     *time.Time `json:"moved_from"`
	// The secret of the client's booking page /b/<token>.
	ClientToken string `json:"client_token,omitempty"`
	// The client's review of this visit, if they left one.
	ReviewRating *int `json:"review_rating"`
}

const (
	StatusConfirmed       = "confirmed"
	StatusCancelledClient = "cancelled_client"
	StatusCancelledMaster = "cancelled_master"
	StatusCompleted       = "completed"
	StatusNoShow          = "no_show"

	SourceOnline = "online"
	SourceManual = "manual"
)
