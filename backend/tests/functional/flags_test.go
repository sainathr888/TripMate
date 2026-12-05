package functional_test

import (
	"context"
	"testing"

	"github.com/open-feature/go-sdk/openfeature"

	"gitlab.com/tripmate-group/tripmate/backend/internal/adapters/flags"
	"gitlab.com/tripmate-group/tripmate/backend/internal/app"
)

func evaluateWith(t *testing.T, overrides string) app.Flags {
	t.Helper()
	provider, err := flags.NewOverrideProvider(overrides)
	if err != nil {
		t.Fatal(err)
	}
	if err := openfeature.SetNamedProviderAndWait(t.Name(), provider); err != nil {
		t.Fatal(err)
	}
	return flags.Source(openfeature.NewClient(t.Name()))(context.Background())
}

func TestFlagsDefaultToSpecWithoutOverrides(t *testing.T) {
	if got := evaluateWith(t, ""); got != app.DefaultFlags() {
		t.Fatalf("got %+v, want spec defaults %+v", got, app.DefaultFlags())
	}
}

func TestFlagOverridesApply(t *testing.T) {
	if got := evaluateWith(t, `{"trip-creation": false}`); got.TripCreation {
		t.Fatal("override must turn trip creation off")
	}
}

func TestFlagOverridesRejectUnknownKeysAndBadJSON(t *testing.T) {
	for _, raw := range []string{`{"trip-creaton": false}`, `{"trip-creation": "no"}`, `{"trip-creation": null}`, `[`} {
		if _, err := flags.NewOverrideProvider(raw); err == nil {
			t.Errorf("%s: must be rejected", raw)
		}
	}
}

type failing struct{}

func (failing) BooleanValue(context.Context, string, bool, openfeature.EvaluationContext, ...openfeature.Option) (bool, error) {
	return false, context.DeadlineExceeded
}

func TestFlagEvaluationFailureFallsBackToDefault(t *testing.T) {
	if got := flags.Evaluate(context.Background(), failing{}); got != app.DefaultFlags() {
		t.Fatalf("got %+v", got)
	}
}

func TestFlagOverridesForOtherSurfacesAreIgnored(t *testing.T) {
	if got := evaluateWith(t, `{"theme-switcher": true}`); got != app.DefaultFlags() {
		t.Fatalf("web-only flag must not change backend flags: %+v", got)
	}
}
