package functional_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gitlab.com/tripmate-group/tripmate/backend/internal/adapters/httpapi"
	"gitlab.com/tripmate-group/tripmate/backend/internal/adapters/memory"
	"gitlab.com/tripmate-group/tripmate/backend/internal/adapters/uuidgen"
	"gitlab.com/tripmate-group/tripmate/backend/internal/app"
)

type client struct {
	t   *testing.T
	srv *httptest.Server
}

func newClient(t *testing.T) client {
	t.Helper()
	return newClientWithFlags(t, app.DefaultFlags())
}

func newClientWithFlags(t *testing.T, flags app.Flags) client {
	t.Helper()
	handler, err := httpapi.NewHandler(app.NewTrips(memory.NewTrips(), uuidgen.NewTripID, func(context.Context) app.Flags { return flags }))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return client{t: t, srv: srv}
}

func (c client) do(method, path string, body any, wantStatus int, out any) {
	c.t.Helper()
	var payload bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&payload).Encode(body); err != nil {
			c.t.Fatal(err)
		}
	}
	req, err := http.NewRequestWithContext(c.t.Context(), method, c.srv.URL+path, &payload)
	if err != nil {
		c.t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.srv.Client().Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != wantStatus {
		var raw bytes.Buffer
		_, _ = raw.ReadFrom(resp.Body)
		c.t.Fatalf("%s %s: status %d, want %d: %s", method, path, resp.StatusCode, wantStatus, raw.String())
	}
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			c.t.Fatal(err)
		}
	}
}

func TestTripLifecycleOverHTTP(t *testing.T) {
	t.Parallel()
	c := newClient(t)

	var health httpapi.Health
	c.do(http.MethodGet, "/healthz", nil, http.StatusOK, &health)

	var created httpapi.Trip
	c.do(http.MethodPost, "/trips", httpapi.CreateTripRequest{Name: "Iceland ring road"}, http.StatusCreated, &created)
	if created.Status != "draft" || created.Version != 1 || len(created.AvailableEvents) != 2 {
		t.Fatalf("unexpected created trip: %+v", created)
	}

	steps := []struct {
		event   httpapi.TripEvent
		version int64
		status  httpapi.TripStatus
	}{{"plan", 1, "planned"}, {"start", 2, "ongoing"}, {"complete", 3, "completed"}}
	for _, step := range steps {
		var got httpapi.Trip
		c.do(http.MethodPost, "/trips/"+created.Id+"/transitions",
			httpapi.TransitionRequest{Event: step.event, ExpectedVersion: step.version}, http.StatusOK, &got)
		if got.Status != step.status || got.Version != step.version+1 {
			t.Fatalf("after %s: %+v", step.event, got)
		}
	}

	var fetched httpapi.Trip
	c.do(http.MethodGet, "/trips/"+created.Id, nil, http.StatusOK, &fetched)
	if fetched.Status != "completed" || len(fetched.AvailableEvents) != 0 {
		t.Fatalf("completed trip must be terminal: %+v", fetched)
	}

	var list httpapi.TripList
	c.do(http.MethodGet, "/trips", nil, http.StatusOK, &list)
	if len(list.Items) != 1 {
		t.Fatalf("list: %+v", list)
	}
}

func TestProblemResponses(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	var created httpapi.Trip
	c.do(http.MethodPost, "/trips", httpapi.CreateTripRequest{Name: "Kyoto"}, http.StatusCreated, &created)
	transitions := "/trips/" + created.Id + "/transitions"

	cases := []struct {
		name   string
		method string
		path   string
		body   any
		status int
		code   httpapi.ProblemCode
	}{
		{"blank name", http.MethodPost, "/trips", httpapi.CreateTripRequest{Name: "   "}, http.StatusUnprocessableEntity, httpapi.InvalidName},
		{"schema violation", http.MethodPost, "/trips", map[string]any{"name": ""}, http.StatusBadRequest, httpapi.BadRequest},
		{"unknown field", http.MethodPost, "/trips", map[string]any{"name": "x", "extra": 1}, http.StatusBadRequest, httpapi.BadRequest},
		{"unknown event", http.MethodPost, transitions, map[string]any{"event": "teleport", "expectedVersion": 1}, http.StatusBadRequest, httpapi.BadRequest},
		{"stale version", http.MethodPost, transitions, httpapi.TransitionRequest{Event: "plan", ExpectedVersion: 9}, http.StatusConflict, httpapi.VersionConflict},
		{"illegal transition", http.MethodPost, transitions, httpapi.TransitionRequest{Event: "complete", ExpectedVersion: 1}, http.StatusUnprocessableEntity, httpapi.InvalidTransition},
		{"missing trip", http.MethodGet, "/trips/does-not-exist", nil, http.StatusNotFound, httpapi.NotFound},
		{"transition missing trip", http.MethodPost, "/trips/does-not-exist/transitions", httpapi.TransitionRequest{Event: "plan", ExpectedVersion: 1}, http.StatusNotFound, httpapi.NotFound},
	}
	for _, tc := range cases {
		var problem httpapi.Problem
		c.do(tc.method, tc.path, tc.body, tc.status, &problem)
		if problem.Code != tc.code || problem.Message == "" {
			t.Errorf("%s: got %+v, want code %s", tc.name, problem, tc.code)
		}
	}
}

func TestContractEnumsMatchDomain(t *testing.T) {
	t.Parallel()
	c := newClient(t)
	var created httpapi.Trip
	c.do(http.MethodPost, "/trips", httpapi.CreateTripRequest{Name: "Enum check"}, http.StatusCreated, &created)
	if !created.Status.Valid() {
		t.Fatalf("status %q missing from OpenAPI enum", created.Status)
	}
	for _, e := range created.AvailableEvents {
		if !e.Valid() {
			t.Fatalf("event %q missing from OpenAPI enum", e)
		}
	}
}

func TestCreateTripIsUnavailableWhenFlagIsOff(t *testing.T) {
	flags := app.DefaultFlags()
	flags.TripCreation = false
	c := newClientWithFlags(t, flags)
	var problem map[string]any
	c.do(http.MethodPost, "/trips", map[string]any{"name": "Rome"}, http.StatusServiceUnavailable, &problem)
	if problem["code"] != "feature_disabled" {
		t.Fatalf("got %v", problem)
	}
}
