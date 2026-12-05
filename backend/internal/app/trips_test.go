package app_test

import (
	"context"
	"errors"
	"testing"

	"gitlab.com/tripmate-group/tripmate/backend/internal/app"
	"gitlab.com/tripmate-group/tripmate/backend/internal/domain/trip"
)

type fakeRepo struct {
	trips     map[trip.ID]trip.Trip
	insertErr error
	updateErr error
}

func (f fakeRepo) List(context.Context) ([]trip.Trip, error) {
	out := make([]trip.Trip, 0, len(f.trips))
	for _, t := range f.trips {
		out = append(out, t)
	}
	return out, nil
}

func (f fakeRepo) Get(_ context.Context, id trip.ID) (trip.Trip, error) {
	t, ok := f.trips[id]
	if !ok {
		return trip.Trip{}, app.ErrNotFound
	}
	return t, nil
}

func (f fakeRepo) Insert(_ context.Context, t trip.Trip) error {
	if f.insertErr != nil {
		return f.insertErr
	}
	f.trips[t.ID()] = t
	return nil
}

func (f fakeRepo) UpdateIfVersion(_ context.Context, t trip.Trip, expected trip.Version) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	if f.trips[t.ID()].Version() != expected {
		return app.ErrVersionConflict
	}
	f.trips[t.ID()] = t
	return nil
}

func fixedID(raw string) app.IDSource {
	return func() (trip.ID, error) { return trip.ParseID(raw) }
}

func flagsWith(tripCreation bool) app.FlagSource {
	return func(context.Context) app.Flags {
		flags := app.DefaultFlags()
		flags.TripCreation = tripCreation
		return flags
	}
}

func newService(repo fakeRepo) app.Trips {
	return app.NewTrips(repo, fixedID("id-1"), flagsWith(true))
}

func version(t *testing.T, v int64) trip.Version {
	t.Helper()
	parsed, err := trip.ParseVersion(v)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func TestCreateGetListTransition(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc := newService(fakeRepo{trips: map[trip.ID]trip.Trip{}})
	created, err := svc.Create(ctx, "Patagonia")
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Get(ctx, created.ID())
	if err != nil || got != created {
		t.Fatalf("Get: %v %v", got, err)
	}
	all, err := svc.List(ctx)
	if err != nil || len(all) != 1 {
		t.Fatalf("List: %v %v", all, err)
	}
	planned, err := svc.Transition(ctx, app.TransitionCommand{ID: created.ID(), Event: trip.EventPlan, ExpectedVersion: version(t, 1)})
	if err != nil || planned.Status() != trip.StatusPlanned {
		t.Fatalf("Transition: %v %v", planned.Status(), err)
	}
}

func TestCreateErrors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	boom := errors.New("boom")
	if _, err := newService(fakeRepo{trips: map[trip.ID]trip.Trip{}}).Create(ctx, " "); !errors.Is(err, trip.ErrInvalidName) {
		t.Errorf("blank name: %v", err)
	}
	disabled := app.NewTrips(fakeRepo{trips: map[trip.ID]trip.Trip{}}, fixedID("id-1"), flagsWith(false))
	if _, err := disabled.Create(ctx, "Rome"); !errors.Is(err, app.ErrFeatureDisabled) {
		t.Errorf("creation behind a disabled flag: %v", err)
	}
	badIDs := app.NewTrips(fakeRepo{trips: map[trip.ID]trip.Trip{}}, fixedID(""), flagsWith(true))
	if _, err := badIDs.Create(ctx, "Rome"); !errors.Is(err, trip.ErrInvalidID) {
		t.Errorf("id source failure: %v", err)
	}
	if _, err := newService(fakeRepo{trips: map[trip.ID]trip.Trip{}, insertErr: boom}).Create(ctx, "Rome"); !errors.Is(err, boom) {
		t.Errorf("insert failure: %v", err)
	}
}

func TestTransitionErrors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	boom := errors.New("boom")
	seed := func(repo fakeRepo) (app.Trips, trip.ID) {
		svc := newService(repo)
		created, err := svc.Create(ctx, "Oslo")
		if err != nil {
			t.Fatal(err)
		}
		return svc, created.ID()
	}
	cases := []struct {
		name  string
		repo  fakeRepo
		event trip.Event
		ver   int64
		want  error
	}{
		{"stale version", fakeRepo{trips: map[trip.ID]trip.Trip{}}, trip.EventPlan, 5, app.ErrVersionConflict},
		{"illegal event", fakeRepo{trips: map[trip.ID]trip.Trip{}}, trip.EventComplete, 1, trip.ErrInvalidTransition},
		{"update failure", fakeRepo{trips: map[trip.ID]trip.Trip{}, updateErr: boom}, trip.EventPlan, 1, boom},
	}
	for _, tc := range cases {
		svc, id := seed(tc.repo)
		_, err := svc.Transition(ctx, app.TransitionCommand{ID: id, Event: tc.event, ExpectedVersion: version(t, tc.ver)})
		if !errors.Is(err, tc.want) {
			t.Errorf("%s: got %v want %v", tc.name, err, tc.want)
		}
	}
	missing, err := trip.ParseID("missing")
	if err != nil {
		t.Fatal(err)
	}
	svc := newService(fakeRepo{trips: map[trip.ID]trip.Trip{}})
	if _, err := svc.Transition(ctx, app.TransitionCommand{ID: missing, Event: trip.EventPlan, ExpectedVersion: version(t, 1)}); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("missing: %v", err)
	}
}
