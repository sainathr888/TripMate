package uuidgen

import (
	"fmt"

	"github.com/google/uuid"

	"gitlab.com/tripmate-group/tripmate/backend/internal/domain/trip"
)

func NewTripID() (trip.ID, error) {
	raw, err := uuid.NewV7()
	if err != nil {
		return trip.ID{}, fmt.Errorf("generate uuid: %w", err)
	}
	return trip.ParseID(raw.String())
}
