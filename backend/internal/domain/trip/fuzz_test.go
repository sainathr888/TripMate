package trip_test

import (
	"errors"
	"testing"
	"unicode/utf8"

	"gitlab.com/tripmate-group/tripmate/backend/internal/domain/trip"
)

func FuzzParseName(f *testing.F) {
	for _, seed := range []string{"", " ", "Lisbon", "\u00a0Kyoto\t", string([]byte{0xff})} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		name, err := trip.ParseName(raw)
		if err != nil {
			if !errors.Is(err, trip.ErrInvalidName) {
				t.Fatalf("unexpected error type: %v", err)
			}
			return
		}
		n := utf8.RuneCountInString(name.String())
		if n < 1 || n > 120 {
			t.Fatalf("accepted name with %d runes", n)
		}
	})
}

func FuzzParseEvent(f *testing.F) {
	for _, e := range trip.Events() {
		f.Add(string(e))
	}
	f.Add("PLAN")
	f.Fuzz(func(t *testing.T, raw string) {
		event, err := trip.ParseEvent(raw)
		if err == nil && string(event) != raw {
			t.Fatalf("ParseEvent(%q) = %q", raw, event)
		}
		if err != nil && !errors.Is(err, trip.ErrUnknownEvent) {
			t.Fatalf("unexpected error type: %v", err)
		}
	})
}
