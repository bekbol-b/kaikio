package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kaikio/internal/catalog"
	"kaikio/internal/models"
	"kaikio/internal/store/postgres/sqlcdb"
)

// CatalogRepo is catalog.Repo.
type CatalogRepo struct {
	q *sqlcdb.Queries
}

func NewCatalogRepo(pool *pgxpool.Pool) *CatalogRepo {
	return &CatalogRepo{q: sqlcdb.New(pool)}
}

func (r *CatalogRepo) List(ctx context.Context, masterID int64, onlyActive bool) ([]models.Service, error) {
	rows, err := r.q.ListServices(ctx, sqlcdb.ListServicesParams{MasterID: masterID, OnlyActive: onlyActive})
	if err != nil {
		return nil, err
	}
	out := make([]models.Service, 0, len(rows))
	for _, row := range rows {
		s, err := service(sqlcdb.GetServiceRow(row))
		if err != nil {
			return nil, err
		}
		out = append(out, *s)
	}
	return out, nil
}

func (r *CatalogRepo) Get(ctx context.Context, masterID, id int64, onlyActive bool) (*models.Service, error) {
	row, err := r.q.GetService(ctx, sqlcdb.GetServiceParams{ID: id, MasterID: masterID, OnlyActive: onlyActive})
	if err != nil {
		return nil, catalogErr(err)
	}
	return service(row)
}

func (r *CatalogRepo) Create(ctx context.Context, masterID int64, in catalog.Input) (*models.Service, error) {
	details, translations, err := texts(in)
	if err != nil {
		return nil, err
	}
	row, err := r.q.CreateService(ctx, sqlcdb.CreateServiceParams{
		MasterID: masterID, Name: in.Name, Description: in.Description, Details: details, Translations: translations,
		Price: int32(in.Price), DurationMin: int32(in.DurationMin), IsActive: in.IsActive, SortOrder: int32(in.SortOrder),
	})
	if err != nil {
		return nil, err
	}
	return service(sqlcdb.GetServiceRow(row))
}

func (r *CatalogRepo) Update(ctx context.Context, masterID, id int64, in catalog.Input) (*models.Service, error) {
	details, translations, err := texts(in)
	if err != nil {
		return nil, err
	}
	row, err := r.q.UpdateService(ctx, sqlcdb.UpdateServiceParams{
		ID: id, MasterID: masterID, Name: in.Name, Description: in.Description, Details: details, Translations: translations,
		Price: int32(in.Price), DurationMin: int32(in.DurationMin), IsActive: in.IsActive, SortOrder: int32(in.SortOrder),
	})
	if err != nil {
		return nil, catalogErr(err)
	}
	return service(sqlcdb.GetServiceRow(row))
}

func (r *CatalogRepo) Delete(ctx context.Context, masterID, id int64) error {
	n, err := r.q.DeleteService(ctx, sqlcdb.DeleteServiceParams{ID: id, MasterID: masterID})
	if err != nil {
		return err
	}
	if n == 0 {
		return catalog.ErrNotFound
	}
	return nil
}

// texts encodes the JSONB columns; a nil map stays NULL, which UPDATE
// reads as "keep".
func texts(in catalog.Input) (details, translations []byte, err error) {
	if in.Details != nil {
		if details, err = json.Marshal(in.Details); err != nil {
			return nil, nil, err
		}
	}
	if in.Translations != nil {
		if translations, err = json.Marshal(in.Translations); err != nil {
			return nil, nil, err
		}
	}
	return details, translations, nil
}

func service(row sqlcdb.GetServiceRow) (*models.Service, error) {
	s := &models.Service{
		ID: row.ID, MasterID: row.MasterID, Name: row.Name, Description: row.Description, Price: int(row.Price),
		DurationMin: int(row.DurationMin), IsActive: row.IsActive, SortOrder: int(row.SortOrder),
	}
	if err := json.Unmarshal(row.Details, &s.Details); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(row.Translations, &s.Translations); err != nil {
		return nil, err
	}
	return s, nil
}

func catalogErr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return catalog.ErrNotFound
	}
	return err
}
