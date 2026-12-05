package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	middleware "github.com/oapi-codegen/nethttp-middleware"

	"gitlab.com/tripmate-group/tripmate/backend/internal/app"
	"gitlab.com/tripmate-group/tripmate/backend/internal/domain/trip"
)

type server struct {
	trips app.Trips
}

func NewHandler(trips app.Trips) (http.Handler, error) {
	spec, err := GetSwagger()
	if err != nil {
		return nil, fmt.Errorf("load embedded openapi spec: %w", err)
	}
	spec.Servers = nil
	strict := NewStrictHandlerWithOptions(server{trips: trips}, nil, StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  badRequest,
		ResponseErrorHandlerFunc: internalError,
	})
	validate := middleware.OapiRequestValidatorWithOptions(spec, &middleware.Options{
		ErrorHandler: func(w http.ResponseWriter, message string, _ int) {
			writeProblem(w, http.StatusBadRequest, Problem{Code: BadRequest, Message: message})
		},
	})
	return validate(Handler(strict)), nil
}

func (server) GetHealth(context.Context, GetHealthRequestObject) (GetHealthResponseObject, error) {
	return GetHealth200JSONResponse{Status: Ok}, nil
}

func (s server) ListTrips(ctx context.Context, _ ListTripsRequestObject) (ListTripsResponseObject, error) {
	trips, err := s.trips.List(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Trip, 0, len(trips))
	for _, t := range trips {
		items = append(items, toDTO(t))
	}
	return ListTrips200JSONResponse{Items: items}, nil
}

func (s server) CreateTrip(ctx context.Context, req CreateTripRequestObject) (CreateTripResponseObject, error) {
	created, err := s.trips.Create(ctx, req.Body.Name)
	if errors.Is(err, trip.ErrInvalidName) {
		return CreateTrip422JSONResponse{Code: InvalidName, Message: err.Error()}, nil
	}
	if errors.Is(err, app.ErrFeatureDisabled) {
		return CreateTrip503JSONResponse{Code: FeatureDisabled, Message: "trip creation is temporarily disabled"}, nil
	}
	if err != nil {
		return nil, err
	}
	return CreateTrip201JSONResponse(toDTO(created)), nil
}

func (s server) GetTrip(ctx context.Context, req GetTripRequestObject) (GetTripResponseObject, error) {
	id, err := trip.ParseID(req.TripId)
	if errors.Is(err, trip.ErrInvalidID) {
		return GetTrip404JSONResponse{Code: NotFound, Message: err.Error()}, nil
	}
	if err != nil {
		return nil, err
	}
	found, err := s.trips.Get(ctx, id)
	if errors.Is(err, app.ErrNotFound) {
		return GetTrip404JSONResponse{Code: NotFound, Message: err.Error()}, nil
	}
	if err != nil {
		return nil, err
	}
	return GetTrip200JSONResponse(toDTO(found)), nil
}

func (s server) TransitionTrip(ctx context.Context, req TransitionTripRequestObject) (TransitionTripResponseObject, error) {
	id, err := trip.ParseID(req.TripId)
	if errors.Is(err, trip.ErrInvalidID) {
		return TransitionTrip404JSONResponse{Code: NotFound, Message: err.Error()}, nil
	}
	if err != nil {
		return nil, err
	}
	event, err := trip.ParseEvent(string(req.Body.Event))
	if errors.Is(err, trip.ErrUnknownEvent) {
		return TransitionTrip422JSONResponse{Code: InvalidTransition, Message: err.Error()}, nil
	}
	if err != nil {
		return nil, err
	}
	expected, err := trip.ParseVersion(req.Body.ExpectedVersion)
	if errors.Is(err, trip.ErrInvalidVersion) {
		return TransitionTrip409JSONResponse{Code: VersionConflict, Message: err.Error()}, nil
	}
	if err != nil {
		return nil, err
	}
	updated, err := s.trips.Transition(ctx, app.TransitionCommand{ID: id, Event: event, ExpectedVersion: expected})
	switch {
	case err == nil:
		return TransitionTrip200JSONResponse(toDTO(updated)), nil
	case errors.Is(err, app.ErrNotFound):
		return TransitionTrip404JSONResponse{Code: NotFound, Message: err.Error()}, nil
	case errors.Is(err, app.ErrVersionConflict):
		return TransitionTrip409JSONResponse{Code: VersionConflict, Message: err.Error()}, nil
	case errors.Is(err, trip.ErrInvalidTransition):
		return TransitionTrip422JSONResponse{Code: InvalidTransition, Message: err.Error()}, nil
	default:
		return nil, err
	}
}

func toDTO(t trip.Trip) Trip {
	events := make([]TripEvent, 0, len(t.AvailableEvents()))
	for _, e := range t.AvailableEvents() {
		events = append(events, TripEvent(e))
	}
	return Trip{
		Id:              t.ID().String(),
		Name:            t.Name().String(),
		Status:          TripStatus(t.Status()),
		Version:         t.Version().Int64(),
		AvailableEvents: events,
	}
}

func badRequest(w http.ResponseWriter, _ *http.Request, err error) {
	writeProblem(w, http.StatusBadRequest, Problem{Code: BadRequest, Message: err.Error()})
}

func internalError(w http.ResponseWriter, _ *http.Request, _ error) {
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

func writeProblem(w http.ResponseWriter, status int, problem Problem) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(problem); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
