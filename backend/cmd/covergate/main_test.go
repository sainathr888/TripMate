package main

import (
	"strings"
	"testing"
)

const profile = `mode: atomic
example.com/m/internal/domain/a.go:1.1,2.2 3 1
example.com/m/internal/domain/a.go:3.1,4.2 1 0
example.com/m/internal/domain/a.go:3.1,4.2 1 2
example.com/m/internal/app/b.go:1.1,2.2 2 0
example.com/m/internal/app/b_gen.go:1.1,2.2 50 0
`

func policy() Policy {
	return Policy{Module: "example.com/m", Exclude: []string{`_gen\.go$`}, Total: 50, Packages: map[string]float64{"internal/domain": 100}}
}

func TestTallyMergesBlocksAndExcludesGenerated(t *testing.T) {
	t.Parallel()
	got, err := Tally(strings.NewReader(profile), policy())
	if err != nil {
		t.Fatal(err)
	}
	if got["internal/domain"] != (tally{covered: 4, total: 4}) || got["internal/app"] != (tally{covered: 0, total: 2}) {
		t.Fatalf("got %+v", got)
	}
}

func TestEvaluateEnforcesThresholds(t *testing.T) {
	t.Parallel()
	byPkg, err := Tally(strings.NewReader(profile), policy())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Evaluate(byPkg, policy()); err != nil {
		t.Fatalf("66%% total with 100%% domain should pass: %v", err)
	}
	strict := policy()
	strict.Total = 90
	strict.Packages["internal/app"] = 10
	strict.Packages["internal/missing"] = 1
	_, err = Evaluate(byPkg, strict)
	for _, want := range []string{"total coverage", "internal/app coverage", "internal/missing"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want failure mentioning %q, got %v", want, err)
		}
	}
}

func TestMalformedInput(t *testing.T) {
	t.Parallel()
	for _, line := range []string{"garbage", "f.go:1.1,2.2 x 1", "f.go:1.1,2.2 1"} {
		if _, err := Tally(strings.NewReader(line), policy()); err == nil {
			t.Errorf("%q should be rejected", line)
		}
	}
	bad := policy()
	bad.Exclude = []string{"("}
	if _, err := Tally(strings.NewReader(""), bad); err == nil {
		t.Error("invalid exclude regexp should be rejected")
	}
}
