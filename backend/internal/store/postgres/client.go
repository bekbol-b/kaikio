package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"kaikio/internal/client"
	"kaikio/internal/models"
	"kaikio/internal/store/postgres/sqlcdb"
)

// ClientRepo is client.Repo.
type ClientRepo struct {
	q *sqlcdb.Queries
}

func NewClientRepo(pool *pgxpool.Pool) *ClientRepo {
	return &ClientRepo{q: sqlcdb.New(pool)}
}

func (r *ClientRepo) List(ctx context.Context, masterID int64) ([]client.Client, error) {
	return r.list(ctx, masterID, "")
}

func (r *ClientRepo) list(ctx context.Context, masterID int64, phone string) ([]client.Client, error) {
	rows, err := r.q.ListClients(ctx, sqlcdb.ListClientsParams{MasterID: masterID, Phone: phone})
	if err != nil {
		return nil, err
	}
	out := make([]client.Client, 0, len(rows))
	for _, row := range rows {
		out = append(out, client.Client{
			Phone: row.Phone, Name: row.Name, Note: row.Note, Bookings: int(row.Bookings), Visits: int(row.Visits),
			NoShows: int(row.NoShows), Spent: int(row.Spent), FirstAt: row.FirstAt,
			LastVisit: timeOrNil(row.LastVisit), NextAt: timeOrNil(row.NextAt),
		})
	}
	return out, nil
}

func (r *ClientRepo) Get(ctx context.Context, masterID int64, phone string) (*client.Client, []models.Booking, error) {
	clients, err := r.list(ctx, masterID, phone)
	if err != nil {
		return nil, nil, err
	}
	if len(clients) == 0 {
		return nil, nil, client.ErrNotFound
	}
	rows, err := r.q.ClientBookings(ctx, sqlcdb.ClientBookingsParams{MasterID: masterID, Phone: phone})
	if err != nil {
		return nil, nil, err
	}
	history := make([]models.Booking, 0, len(rows))
	for _, row := range rows {
		history = append(history, *bookingModel(sqlcdb.GetBookingRow(row)))
	}
	return &clients[0], history, nil
}

func (r *ClientRepo) SetNote(ctx context.Context, masterID int64, phone, note string) error {
	n, err := r.q.SetClientNote(ctx, sqlcdb.SetClientNoteParams{MasterID: masterID, Phone: phone, Note: note})
	if err != nil {
		return err
	}
	if n == 0 {
		return client.ErrNotFound
	}
	return nil
}

// timeOrNil reads a nullable timestamptz that sqlc can't type (an aggregate
// with FILTER).
func timeOrNil(v any) *time.Time {
	if t, ok := v.(time.Time); ok {
		return &t
	}
	return nil
}
