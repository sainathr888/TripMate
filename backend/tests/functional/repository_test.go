package functional_test

import (
	"testing"

	"gitlab.com/tripmate-group/tripmate/backend/internal/adapters/memory"
	"gitlab.com/tripmate-group/tripmate/backend/internal/adapters/uuidgen"
	"gitlab.com/tripmate-group/tripmate/backend/internal/app"
	"gitlab.com/tripmate-group/tripmate/backend/tests/repocontract"
)

func TestMemoryRepositoryHonoursContract(t *testing.T) {
	t.Parallel()
	repocontract.Run(t, func(*testing.T) app.TripRepository { return memory.NewTrips() }, uuidgen.NewTripID)
}
