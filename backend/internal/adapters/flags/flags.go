package flags

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/memprovider"

	"gitlab.com/tripmate-group/tripmate/backend/internal/app"
)

type BooleanEvaluator interface {
	BooleanValue(ctx context.Context, flag string, defaultValue bool, evalCtx openfeature.EvaluationContext, options ...openfeature.Option) (bool, error)
}

func Source(client BooleanEvaluator) app.FlagSource {
	return func(ctx context.Context) app.Flags { return Evaluate(ctx, client) }
}

func NewOverrideProvider(raw string) (*memprovider.InMemoryProvider, error) {
	overrides := map[string]*bool{}
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &overrides); err != nil {
			return nil, fmt.Errorf("flag overrides must be a JSON object of flag key to boolean: %w", err)
		}
	}
	flags := make(map[string]memprovider.InMemoryFlag, len(overrides))
	for key, value := range overrides {
		if !slices.Contains(SpecKeys(), key) {
			return nil, fmt.Errorf("unknown flag %q in overrides; declare it in specs/flags/flags.json", key)
		}
		if value == nil {
			return nil, fmt.Errorf("flag %q must be true or false, not null", key)
		}
		if !slices.Contains(Keys(), key) {
			continue
		}
		flags[key] = memprovider.InMemoryFlag{
			Key:            key,
			State:          memprovider.Enabled,
			DefaultVariant: "value",
			Variants:       map[string]any{"value": *value},
		}
	}
	return memprovider.NewInMemoryProvider(flags), nil
}
