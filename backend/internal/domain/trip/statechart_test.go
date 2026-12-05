package trip_test

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"gitlab.com/tripmate-group/tripmate/backend/internal/domain/trip"
)

type chartSpec struct {
	Initial     string   `json:"initial"`
	States      []string `json:"states"`
	Final       []string `json:"final"`
	Events      []string `json:"events"`
	Transitions []struct {
		From  string `json:"from"`
		Event string `json:"event"`
		To    string `json:"to"`
	} `json:"transitions"`
}

func loadChart(t *testing.T) chartSpec {
	t.Helper()
	raw, err := os.ReadFile("../../../../specs/statecharts/trip-lifecycle.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec chartSpec
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatal(err)
	}
	return spec
}

func (c chartSpec) next(from, event string) (string, bool) {
	for _, tr := range c.Transitions {
		if tr.From == from && tr.Event == event {
			return tr.To, true
		}
	}
	return "", false
}

func TestDomainConformsToStatechartSpec(t *testing.T) {
	t.Parallel()
	spec := loadChart(t)
	if string(trip.InitialStatus) != spec.Initial {
		t.Fatalf("initial: domain %s, spec %s", trip.InitialStatus, spec.Initial)
	}
	type node struct {
		trip  trip.Trip
		depth int
	}
	frontier := []node{{trip: mustTrip(t)}}
	visited := map[trip.Status]bool{}
	for len(frontier) > 0 {
		current := frontier[0]
		frontier = frontier[1:]
		visited[current.trip.Status()] = true
		if current.depth > len(spec.States)+1 {
			continue
		}
		for _, e := range trip.Events() {
			want, allowed := spec.next(string(current.trip.Status()), string(e))
			got, err := current.trip.Apply(e)
			switch {
			case allowed && (err != nil || string(got.Status()) != want):
				t.Fatalf("%s --%s--> want %s, got %s (%v)", current.trip.Status(), e, want, got.Status(), err)
			case !allowed && err == nil:
				t.Fatalf("%s --%s--> must be rejected", current.trip.Status(), e)
			case allowed:
				frontier = append(frontier, node{trip: got, depth: current.depth + 1})
			}
		}
		wantEvents := slices.DeleteFunc(slices.Clone(spec.Events), func(e string) bool {
			_, ok := spec.next(string(current.trip.Status()), e)
			return !ok
		})
		gotEvents := []string{}
		for _, e := range current.trip.AvailableEvents() {
			gotEvents = append(gotEvents, string(e))
		}
		if !slices.Equal(gotEvents, wantEvents) {
			t.Fatalf("%s available events: got %v want %v", current.trip.Status(), gotEvents, wantEvents)
		}
	}
	if len(visited) != len(spec.States) {
		t.Fatalf("visited %d of %d states", len(visited), len(spec.States))
	}
}
