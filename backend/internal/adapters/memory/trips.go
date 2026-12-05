package memory

import (
	"context"
	"fmt"
	"sync"

	"gitlab.com/tripmate-group/tripmate/backend/internal/app"
	"gitlab.com/tripmate-group/tripmate/backend/internal/domain/trip"
)

type Trips struct {
	mu    *sync.Mutex
	order *[]trip.ID
	byID  map[trip.ID]trip.Trip
}

func NewTrips() Trips {
	return Trips{mu: &sync.Mutex{}, order: &[]trip.ID{}, byID: map[trip.ID]trip.Trip{}}
}

func (r Trips) List(context.Context) ([]trip.Trip, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]trip.Trip, 0, len(*r.order))
	for _, id := range *r.order {
		out = append(out, r.byID[id])
	}
	return out, nil
}

func (r Trips) Get(_ context.Context, id trip.ID) (trip.Trip, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.byID[id]
	if !ok {
		return trip.Trip{}, fmt.Errorf("%w: %s", app.ErrNotFound, id)
	}
	return t, nil
}

func (r Trips) Insert(_ context.Context, t trip.Trip) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.byID[t.ID()]; exists {
		return fmt.Errorf("trip %s already exists", t.ID())
	}
	r.byID[t.ID()] = t
	*r.order = append(*r.order, t.ID())
	return nil
}

func (r Trips) UpdateIfVersion(_ context.Context, t trip.Trip, expected trip.Version) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	current, ok := r.byID[t.ID()]
	if !ok {
		return fmt.Errorf("%w: %s", app.ErrNotFound, t.ID())
	}
	if current.Version() != expected {
		return fmt.Errorf("%w: expected version %d", app.ErrVersionConflict, expected.Int64())
	}
	r.byID[t.ID()] = t
	return nil
}
