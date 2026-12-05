package main

import (
	"os"
	"strings"
	"testing"
)

func validSpec() Spec {
	return Spec{
		ID:      "door",
		Initial: "closed",
		States:  []string{"closed", "open", "gone"},
		Final:   []string{"gone"},
		Events:  []string{"open", "close", "remove"},
		Transitions: []Transition{
			{From: "closed", Event: "open", To: "open"},
			{From: "open", Event: "close", To: "closed"},
			{From: "closed", Event: "remove", To: "gone"},
		},
	}
}

func TestRepositorySpecIsValid(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../../../specs/statecharts/trip-lifecycle.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(raw); err != nil {
		t.Fatal(err)
	}
}

func TestValidateRejectsBrokenSpecs(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		mutate func(Spec) Spec
		want   string
	}{
		"undeclared initial": {func(s Spec) Spec { s.Initial = "x"; return s }, "initial state"},
		"undeclared final":   {func(s Spec) Spec { s.Final = []string{"x"}; return s }, "final state \"x\""},
		"bad identifier":     {func(s Spec) Spec { s.Events = append(s.Events, "Bad-Name"); return s }, "must match"},
		"duplicate state":    {func(s Spec) Spec { s.States = append(s.States, "open"); return s }, "declared twice"},
		"no events":          {func(s Spec) Spec { s.Events = nil; s.Transitions = nil; return s }, "at least one event"},
		"undeclared state": {func(s Spec) Spec {
			s.Transitions = append(s.Transitions, Transition{From: "open", Event: "remove", To: "x"})
			return s
		}, "undeclared state"},
		"undeclared event": {func(s Spec) Spec {
			s.Transitions = append(s.Transitions, Transition{From: "open", Event: "kick", To: "gone"})
			return s
		}, "undeclared event"},
		"non deterministic": {func(s Spec) Spec {
			s.Transitions = append(s.Transitions, Transition{From: "closed", Event: "open", To: "gone"})
			return s
		}, "non-deterministic"},
		"leaves final": {func(s Spec) Spec {
			s.Transitions = append(s.Transitions, Transition{From: "gone", Event: "open", To: "open"})
			return s
		}, "leaves final"},
		"unreachable": {func(s Spec) Spec { s.States = append(s.States, "lost"); return s }, "unreachable"},
		"trapped": {func(s Spec) Spec {
			s.Transitions = []Transition{{From: "closed", Event: "open", To: "open"}, {From: "closed", Event: "remove", To: "gone"}}
			return s
		}, "cannot reach a final state"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			problems := Validate(tc.mutate(validSpec()))
			joined := ""
			for _, p := range problems {
				joined += p.Error() + "\n"
			}
			if !strings.Contains(joined, tc.want) {
				t.Fatalf("want problem containing %q, got:\n%s", tc.want, joined)
			}
		})
	}
	if problems := Validate(validSpec()); len(problems) != 0 {
		t.Fatalf("valid spec rejected: %v", problems)
	}
}

func TestParseRejectsUnknownFields(t *testing.T) {
	t.Parallel()
	if _, err := Parse([]byte(`{"id":"x","surprise":true}`)); err == nil {
		t.Fatal("expected unknown field error")
	}
}

func TestRenderersCoverEveryTransition(t *testing.T) {
	t.Parallel()
	spec := validSpec()
	goSrc := RenderGo(spec, "door", "door.json")
	tsSrc := RenderTS(spec, "door.json")
	md := RenderMermaid(spec, "door.json")
	for _, want := range []string{"DO NOT EDIT", "case EventOpen:\n\t\t\treturn StatusOpen, true", "const InitialStatus = StatusClosed"} {
		if !strings.Contains(goSrc, want) {
			t.Errorf("go output missing %q", want)
		}
	}
	for _, want := range []string{`{ from: "closed", event: "remove", to: "gone" }`, `initialTripStatus: TripStatus = "closed"`} {
		if !strings.Contains(tsSrc, want) {
			t.Errorf("ts output missing %q", want)
		}
	}
	for _, want := range []string{"closed --> gone: remove", "gone --> [*]", "[*] --> closed"} {
		if !strings.Contains(md, want) {
			t.Errorf("mermaid output missing %q", want)
		}
	}
}
