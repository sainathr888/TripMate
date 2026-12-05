package trip_test

import (
	"errors"
	"slices"
	"testing"

	"pgregory.net/rapid"

	"gitlab.com/tripmate-group/tripmate/backend/internal/domain/trip"
)

func TestPropertyRandomEventSequencesPreserveInvariants(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		current := mustTripRapid(rt)
		events := rapid.SliceOf(rapid.SampledFrom(trip.Events())).Draw(rt, "events")
		for _, e := range events {
			next, err := current.Apply(e)
			switch {
			case err == nil:
				if next.Version().Int64() != current.Version().Int64()+1 {
					rt.Fatalf("version must increase by exactly one")
				}
				if current.Status().IsFinal() {
					rt.Fatalf("final status %s must be absorbing", current.Status())
				}
				if !slices.Contains(current.AvailableEvents(), e) {
					rt.Fatalf("applied event %s not advertised as available", e)
				}
			case errors.Is(err, trip.ErrInvalidTransition):
				if next != current {
					rt.Fatalf("rejected event must not change the trip")
				}
			default:
				rt.Fatalf("unexpected error: %v", err)
			}
			if !slices.Contains(trip.Statuses(), next.Status()) {
				rt.Fatalf("status %q escaped the statechart", next.Status())
			}
			current = next
		}
	})
}

func TestPropertyNameParsingIsIdempotent(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		raw := rapid.String().Draw(rt, "raw")
		first, err := trip.ParseName(raw)
		if err != nil {
			return
		}
		second, err := trip.ParseName(first.String())
		if err != nil || second != first {
			rt.Fatalf("ParseName not idempotent: %q -> %q -> %q (%v)", raw, first, second, err)
		}
	})
}

func mustTripRapid(rt *rapid.T) trip.Trip {
	id, err := trip.ParseID(rapid.StringMatching(`[a-z0-9-]{1,64}`).Draw(rt, "id"))
	if err != nil {
		rt.Fatal(err)
	}
	name, err := trip.ParseName(rapid.StringMatching(`[A-Za-z][A-Za-z ]{0,40}`).Draw(rt, "name"))
	if err != nil {
		rt.Fatal(err)
	}
	return trip.New(id, name)
}
