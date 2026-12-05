package repocontract

import (
	"context"
	"errors"
	"sync"
	"testing"

	"gitlab.com/tripmate-group/tripmate/backend/internal/app"
	"gitlab.com/tripmate-group/tripmate/backend/internal/domain/trip"
)

type Factory func(t *testing.T) app.TripRepository

func Run(t *testing.T, newRepo Factory, newID app.IDSource) {
	t.Helper()
	ctx := t.Context()
	seed := func(t *testing.T, repo app.TripRepository) trip.Trip {
		t.Helper()
		id, err := newID()
		if err != nil {
			t.Fatal(err)
		}
		name, err := trip.ParseName("Contract trip")
		if err != nil {
			t.Fatal(err)
		}
		created := trip.New(id, name)
		if err := repo.Insert(ctx, created); err != nil {
			t.Fatal(err)
		}
		return created
	}

	t.Run("insert then get and list round-trips", func(t *testing.T) {
		repo := newRepo(t)
		first, second := seed(t, repo), seed(t, repo)
		got, err := repo.Get(ctx, first.ID())
		if err != nil || got != first {
			t.Fatalf("Get: %v %v", got, err)
		}
		all, err := repo.List(ctx)
		if err != nil || len(all) != 2 || all[0] != first || all[1] != second {
			t.Fatalf("List must return trips in insertion order: %v %v", all, err)
		}
	})

	t.Run("get missing returns ErrNotFound", func(t *testing.T) {
		repo := newRepo(t)
		id, err := newID()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repo.Get(ctx, id); !errors.Is(err, app.ErrNotFound) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("update with current version succeeds", func(t *testing.T) {
		repo := newRepo(t)
		created := seed(t, repo)
		planned, err := created.Apply(trip.EventPlan)
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.UpdateIfVersion(ctx, planned, created.Version()); err != nil {
			t.Fatal(err)
		}
		got, err := repo.Get(ctx, created.ID())
		if err != nil || got != planned {
			t.Fatalf("Get after update: %v %v", got, err)
		}
	})

	t.Run("update with stale version returns ErrVersionConflict", func(t *testing.T) {
		repo := newRepo(t)
		created := seed(t, repo)
		planned, err := created.Apply(trip.EventPlan)
		if err != nil {
			t.Fatal(err)
		}
		if err := repo.UpdateIfVersion(ctx, planned, planned.Version()); !errors.Is(err, app.ErrVersionConflict) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("update missing returns ErrNotFound", func(t *testing.T) {
		repo := newRepo(t)
		id, err := newID()
		if err != nil {
			t.Fatal(err)
		}
		name, err := trip.ParseName("Ghost")
		if err != nil {
			t.Fatal(err)
		}
		ghost := trip.New(id, name)
		if err := repo.UpdateIfVersion(ctx, ghost, ghost.Version()); !errors.Is(err, app.ErrNotFound) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("concurrent writers with the same expected version: exactly one wins", func(t *testing.T) {
		repo := newRepo(t)
		created := seed(t, repo)
		events := []trip.Event{trip.EventPlan, trip.EventCancel, trip.EventPlan, trip.EventCancel}
		results := make([]error, len(events))
		var wg sync.WaitGroup
		for i, e := range events {
			wg.Go(func() {
				next, err := created.Apply(e)
				if err != nil {
					results[i] = err
					return
				}
				results[i] = repo.UpdateIfVersion(context.WithoutCancel(ctx), next, created.Version())
			})
		}
		wg.Wait()
		wins := 0
		for _, err := range results {
			switch {
			case err == nil:
				wins++
			case !errors.Is(err, app.ErrVersionConflict):
				t.Fatalf("unexpected error: %v", err)
			}
		}
		if wins != 1 {
			t.Fatalf("want exactly one winner, got %d", wins)
		}
	})
}
