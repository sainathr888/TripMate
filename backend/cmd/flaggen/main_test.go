package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func day(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestRepositorySpecIsValid(t *testing.T) {
	raw, err := os.ReadFile("../../../specs/flags/flags.json")
	if err != nil {
		t.Fatal(err)
	}
	spec, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if errs := Validate(spec, day(t, "2026-01-01")); len(errs) > 0 {
		t.Fatal(errs)
	}
}

func TestValidateRejectsBrokenFlags(t *testing.T) {
	good := Flag{Key: "a-flag", Description: "d", Owner: "@me", Expires: "2027-01-01", Surfaces: []string{"web"}}
	cases := map[string]func(Flag) Flag{
		"kebab-case":      func(f Flag) Flag { f.Key = "A_Flag"; return f },
		"description":     func(f Flag) Flag { f.Description = " "; return f },
		"owner":           func(f Flag) Flag { f.Owner = "me"; return f },
		"at least one":    func(f Flag) Flag { f.Surfaces = nil; return f },
		"unknown surface": func(f Flag) Flag { f.Surfaces = []string{"ios"}; return f },
		"YYYY-MM-DD":      func(f Flag) Flag { f.Expires = "soon"; return f },
		"expired":         func(f Flag) Flag { f.Expires = "2025-12-31"; return f },
	}
	for want, mutate := range cases {
		errs := Validate(Spec{Flags: []Flag{mutate(good)}}, day(t, "2026-01-01"))
		if len(errs) != 1 || !strings.Contains(errs[0].Error(), want) {
			t.Errorf("%s: got %v", want, errs)
		}
	}
	if errs := Validate(Spec{Flags: []Flag{good, good}}, day(t, "2026-01-01")); len(errs) != 1 || !strings.Contains(errs[0].Error(), "duplicate") {
		t.Errorf("duplicate: got %v", errs)
	}
}

func TestParseRejectsUnknownFields(t *testing.T) {
	if _, err := Parse([]byte(`{"flags":[{"key":"x","percent":10}]}`)); err == nil {
		t.Fatal("unknown fields must be rejected")
	}
}

func TestRenderersSplitFlagsBySurface(t *testing.T) {
	spec := Spec{Flags: []Flag{
		{Key: "server-only", Default: true, Surfaces: []string{"backend"}},
		{Key: "ui-only", Surfaces: []string{"web"}},
	}}
	app, err := RenderGoApp(spec, "s")
	if err != nil {
		t.Fatal(err)
	}
	adapter, err := RenderGoAdapter(spec, "s")
	if err != nil {
		t.Fatal(err)
	}
	ts := RenderTS(spec, "s")
	if !strings.Contains(app, "ServerOnly: true") || strings.Contains(app, "UiOnly") {
		t.Errorf("go app: %s", app)
	}
	if !strings.Contains(adapter, `"server-only", defaults.ServerOnly`) || strings.Contains(adapter, "UiOnly") {
		t.Errorf("go adapter: %s", adapter)
	}
	if !strings.Contains(ts, `uiOnly: await client.getBooleanValue("ui-only"`) || strings.Contains(ts, "serverOnly") {
		t.Errorf("ts: %s", ts)
	}
}

func TestRunWritesAllOutputs(t *testing.T) {
	dir := t.TempDir()
	err := run([]string{
		"--spec", "../../../specs/flags/flags.json", "--today", "2026-01-01",
		"--go-app-out", dir + "/a.go", "--go-adapter-out", dir + "/b.go", "--ts-out", dir + "/c.ts",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"--today", "nope"}); err == nil {
		t.Fatal("bad --today must fail")
	}
}
