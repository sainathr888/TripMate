package trip_test

import (
	"errors"
	"strings"
	"testing"

	"gitlab.com/tripmate-group/tripmate/backend/internal/domain/trip"
)

func mustTrip(t *testing.T) trip.Trip {
	t.Helper()
	id, err := trip.ParseID("trip-1")
	if err != nil {
		t.Fatal(err)
	}
	name, err := trip.ParseName("  Lisbon  ")
	if err != nil {
		t.Fatal(err)
	}
	return trip.New(id, name)
}

func TestNewTripStartsInInitialStatusAtVersionOne(t *testing.T) {
	t.Parallel()
	got := mustTrip(t)
	if got.Status() != trip.InitialStatus || got.Version().Int64() != 1 {
		t.Fatalf("got status=%s version=%d", got.Status(), got.Version().Int64())
	}
	if got.Name().String() != "Lisbon" || got.ID().String() != "trip-1" {
		t.Fatalf("got name=%q id=%q", got.Name(), got.ID())
	}
}

func TestParseRejectsInvalidInput(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		err  error
		want error
	}{
		{"empty id", second(trip.ParseID("")), trip.ErrInvalidID},
		{"space id", second(trip.ParseID("a b")), trip.ErrInvalidID},
		{"long id", second(trip.ParseID(strings.Repeat("x", 65))), trip.ErrInvalidID},
		{"blank name", second(trip.ParseName("   ")), trip.ErrInvalidName},
		{"long name", second(trip.ParseName(strings.Repeat("é", 121))), trip.ErrInvalidName},
		{"zero version", second(trip.ParseVersion(0)), trip.ErrInvalidVersion},
		{"unknown status", second(trip.ParseStatus("lost")), trip.ErrUnknownStatus},
		{"unknown event", second(trip.ParseEvent("teleport")), trip.ErrUnknownEvent},
	}
	for _, tc := range cases {
		if !errors.Is(tc.err, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, tc.err, tc.want)
		}
	}
}

func second[T any](_ T, err error) error { return err }

func TestApplyIsPureAndBumpsVersion(t *testing.T) {
	t.Parallel()
	before := mustTrip(t)
	after, err := before.Apply(trip.EventPlan)
	if err != nil {
		t.Fatal(err)
	}
	if before.Status() != trip.StatusDraft || before.Version().Int64() != 1 {
		t.Fatal("Apply mutated its receiver")
	}
	if after.Status() != trip.StatusPlanned || after.Version().Int64() != 2 {
		t.Fatalf("got %s v%d", after.Status(), after.Version().Int64())
	}
}

func TestApplyRejectsTransitionsOutsideTheStatechart(t *testing.T) {
	t.Parallel()
	before := mustTrip(t)
	after, err := before.Apply(trip.EventComplete)
	if !errors.Is(err, trip.ErrInvalidTransition) {
		t.Fatalf("got %v", err)
	}
	if after != before {
		t.Fatal("rejected transition must return the unchanged trip")
	}
}

func TestRehydrateRoundTrips(t *testing.T) {
	t.Parallel()
	original := mustTrip(t)
	version, err := trip.ParseVersion(7)
	if err != nil {
		t.Fatal(err)
	}
	got := trip.Rehydrate(original.ID(), original.Name(), trip.StatusOngoing, version)
	if got.Status() != trip.StatusOngoing || got.Version() != version {
		t.Fatalf("got %s v%d", got.Status(), got.Version().Int64())
	}
	status, err := trip.ParseStatus("ongoing")
	if err != nil || status != trip.StatusOngoing {
		t.Fatalf("ParseStatus: %v %v", status, err)
	}
	event, err := trip.ParseEvent("plan")
	if err != nil || event != trip.EventPlan {
		t.Fatalf("ParseEvent: %v %v", event, err)
	}
}

func TestFinalStatuses(t *testing.T) {
	t.Parallel()
	for _, s := range trip.Statuses() {
		want := s == trip.StatusCompleted || s == trip.StatusCancelled
		if s.IsFinal() != want {
			t.Errorf("%s.IsFinal() = %t", s, s.IsFinal())
		}
	}
	if trip.Status("bogus").IsFinal() {
		t.Error("unknown status must not be final")
	}
}
