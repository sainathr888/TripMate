package integration_test

import (
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"gitlab.com/tripmate-group/tripmate/backend/internal/adapters/postgres"
	"gitlab.com/tripmate-group/tripmate/backend/internal/adapters/uuidgen"
	"gitlab.com/tripmate-group/tripmate/backend/internal/app"
	"gitlab.com/tripmate-group/tripmate/backend/internal/domain/trip"
	"gitlab.com/tripmate-group/tripmate/backend/tests/repocontract"
)

func connect(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TRIPMATE_TEST_DATABASE_URL")
	if url == "" {
		t.Fatal("TRIPMATE_TEST_DATABASE_URL is required; run `make db-up` and export it (see .env.example)")
	}
	pool, err := pgxpool.New(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := postgres.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	return pool
}

func TestPostgresRepositoryHonoursContract(t *testing.T) {
	pool := connect(t)
	repocontract.Run(t, func(t *testing.T) app.TripRepository {
		t.Helper()
		if _, err := pool.Exec(t.Context(), "TRUNCATE trips"); err != nil {
			t.Fatal(err)
		}
		return postgres.NewTrips(pool)
	}, uuidgen.NewTripID)
}

func TestSchemaAcceptsEveryDomainStatus(t *testing.T) {
	pool := connect(t)
	repo := postgres.NewTrips(pool)
	name, err := trip.ParseName("Status check")
	if err != nil {
		t.Fatal(err)
	}
	version, err := trip.ParseVersion(1)
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range trip.Statuses() {
		id, err := uuidgen.NewTripID()
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.Insert(t.Context(), trip.Rehydrate(id, name, status, version)); err != nil {
			t.Fatalf("schema rejects domain status %q: %v", status, err)
		}
	}
	if _, err := pool.Exec(t.Context(), "INSERT INTO trips (id, name, status, version) VALUES (gen_random_uuid(), 'x', 'lost', 1)"); err == nil {
		t.Fatal("schema must reject statuses outside the statechart")
	}
}

func TestCorruptRowsAreRejectedOnRead(t *testing.T) {
	pool := connect(t)
	if _, err := pool.Exec(t.Context(), "TRUNCATE trips"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), "INSERT INTO trips (id, name, status, version) VALUES (gen_random_uuid(), '   ', 'draft', 1)"); err != nil {
		t.Fatal(err)
	}
	if _, err := postgres.NewTrips(pool).List(t.Context()); err == nil {
		t.Fatal("rows that violate domain invariants must not be rehydrated")
	}
	nonUUID, err := trip.ParseID("not-a-uuid")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := postgres.NewTrips(pool).Get(t.Context(), nonUUID); err == nil {
		t.Fatal("non-uuid ids cannot exist in postgres")
	}
}

func TestMigrationsRoundTripUpDownUp(t *testing.T) {
	base := connect(t)
	if _, err := base.Exec(t.Context(), "DROP SCHEMA IF EXISTS migration_roundtrip CASCADE; CREATE SCHEMA migration_roundtrip"); err != nil {
		t.Fatal(err)
	}
	cfg := base.Config().Copy()
	cfg.ConnConfig.RuntimeParams["search_path"] = "migration_roundtrip"
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	db := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() { _ = db.Close() })
	migrator, err := postgres.NewMigrator(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Up(t.Context()); err != nil {
		t.Fatalf("up: %v", err)
	}
	if _, err := migrator.DownTo(t.Context(), 0); err != nil {
		t.Fatalf("down to 0: %v", err)
	}
	if _, err := migrator.Up(t.Context()); err != nil {
		t.Fatalf("up after down: %v", err)
	}
}
