package app

import (
	"context"
	"errors"
	"fmt"

	"gitlab.com/tripmate-group/tripmate/backend/internal/domain/trip"
)

var (
	ErrNotFound        = errors.New("trip not found")
	ErrVersionConflict = errors.New("trip version conflict")
	ErrFeatureDisabled = errors.New("feature is disabled")
)

type TripRepository interface {
	List(ctx context.Context) ([]trip.Trip, error)
	Get(ctx context.Context, id trip.ID) (trip.Trip, error)
	Insert(ctx context.Context, t trip.Trip) error
	UpdateIfVersion(ctx context.Context, t trip.Trip, expected trip.Version) error
}

type IDSource func() (trip.ID, error)

type Trips struct {
	repo  TripRepository
	newID IDSource
	flags FlagSource
}

func NewTrips(repo TripRepository, newID IDSource, flags FlagSource) Trips {
	return Trips{repo: repo, newID: newID, flags: flags}
}

func (s Trips) List(ctx context.Context) ([]trip.Trip, error) {
	return s.repo.List(ctx)
}

func (s Trips) Get(ctx context.Context, id trip.ID) (trip.Trip, error) {
	return s.repo.Get(ctx, id)
}

func (s Trips) Create(ctx context.Context, rawName string) (trip.Trip, error) {
	if !s.flags(ctx).TripCreation {
		return trip.Trip{}, ErrFeatureDisabled
	}
	name, err := trip.ParseName(rawName)
	if err != nil {
		return trip.Trip{}, err
	}
	id, err := s.newID()
	if err != nil {
		return trip.Trip{}, fmt.Errorf("generate trip id: %w", err)
	}
	created := trip.New(id, name)
	if err := s.repo.Insert(ctx, created); err != nil {
		return trip.Trip{}, err
	}
	return created, nil
}

type TransitionCommand struct {
	ID              trip.ID
	Event           trip.Event
	ExpectedVersion trip.Version
}

func (s Trips) Transition(ctx context.Context, cmd TransitionCommand) (trip.Trip, error) {
	current, err := s.repo.Get(ctx, cmd.ID)
	if err != nil {
		return trip.Trip{}, err
	}
	if current.Version() != cmd.ExpectedVersion {
		return trip.Trip{}, fmt.Errorf("%w: expected %d, current %d", ErrVersionConflict, cmd.ExpectedVersion.Int64(), current.Version().Int64())
	}
	updated, err := current.Apply(cmd.Event)
	if err != nil {
		return trip.Trip{}, err
	}
	if err := s.repo.UpdateIfVersion(ctx, updated, current.Version()); err != nil {
		return trip.Trip{}, err
	}
	return updated, nil
}
