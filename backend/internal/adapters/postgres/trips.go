package postgres

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"gitlab.com/tripmate-group/tripmate/backend/internal/adapters/postgres/sqlcgen"
	"gitlab.com/tripmate-group/tripmate/backend/internal/app"
	"gitlab.com/tripmate-group/tripmate/backend/internal/domain/trip"
)

//go:embed migrations/*.sql
var migrations embed.FS

func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	dir, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return fmt.Errorf("open migrations: %w", err)
	}
	db := stdlib.OpenDBFromPool(pool)
	provider, err := goose.NewProvider(goose.DialectPostgres, db, dir)
	if err != nil {
		return errors.Join(fmt.Errorf("create migration provider: %w", err), db.Close())
	}
	_, err = provider.Up(ctx)
	return errors.Join(err, db.Close())
}

type Trips struct {
	queries *sqlcgen.Queries
}

func NewTrips(pool *pgxpool.Pool) Trips {
	return Trips{queries: sqlcgen.New(pool)}
}

func (r Trips) List(ctx context.Context) ([]trip.Trip, error) {
	rows, err := r.queries.ListTrips(ctx)
	if err != nil {
		return nil, fmt.Errorf("list trips: %w", err)
	}
	out := make([]trip.Trip, 0, len(rows))
	for _, row := range rows {
		t, err := toDomain(row.ID, row.Name, row.Status, row.Version)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

func (r Trips) Get(ctx context.Context, id trip.ID) (trip.Trip, error) {
	key, err := uuid.Parse(id.String())
	if err != nil {
		return trip.Trip{}, fmt.Errorf("%w: %s", app.ErrNotFound, id)
	}
	row, err := r.queries.GetTrip(ctx, key)
	if errors.Is(err, pgx.ErrNoRows) {
		return trip.Trip{}, fmt.Errorf("%w: %s", app.ErrNotFound, id)
	}
	if err != nil {
		return trip.Trip{}, fmt.Errorf("get trip: %w", err)
	}
	return toDomain(row.ID, row.Name, row.Status, row.Version)
}

func (r Trips) Insert(ctx context.Context, t trip.Trip) error {
	key, err := uuid.Parse(t.ID().String())
	if err != nil {
		return fmt.Errorf("trip id must be a uuid for postgres: %w", err)
	}
	err = r.queries.InsertTrip(ctx, sqlcgen.InsertTripParams{
		ID:      key,
		Name:    t.Name().String(),
		Status:  string(t.Status()),
		Version: t.Version().Int64(),
	})
	if err != nil {
		return fmt.Errorf("insert trip: %w", err)
	}
	return nil
}

func (r Trips) UpdateIfVersion(ctx context.Context, t trip.Trip, expected trip.Version) error {
	key, err := uuid.Parse(t.ID().String())
	if err != nil {
		return fmt.Errorf("%w: %s", app.ErrNotFound, t.ID())
	}
	affected, err := r.queries.UpdateTripIfVersion(ctx, sqlcgen.UpdateTripIfVersionParams{
		ID:              key,
		Status:          string(t.Status()),
		Version:         t.Version().Int64(),
		ExpectedVersion: expected.Int64(),
	})
	if err != nil {
		return fmt.Errorf("update trip: %w", err)
	}
	if affected == 1 {
		return nil
	}
	if _, err := r.Get(ctx, t.ID()); err != nil {
		return err
	}
	return fmt.Errorf("%w: expected version %d", app.ErrVersionConflict, expected.Int64())
}

func toDomain(id uuid.UUID, rawName, rawStatus string, rawVersion int64) (trip.Trip, error) {
	tripID, idErr := trip.ParseID(id.String())
	name, nameErr := trip.ParseName(rawName)
	status, statusErr := trip.ParseStatus(rawStatus)
	version, versionErr := trip.ParseVersion(rawVersion)
	if err := errors.Join(idErr, nameErr, statusErr, versionErr); err != nil {
		return trip.Trip{}, fmt.Errorf("corrupt trip row %s: %w", id, err)
	}
	return trip.Rehydrate(tripID, name, status, version), nil
}
