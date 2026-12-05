package trip

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrInvalidID         = errors.New("trip id must be 1-64 non-space characters")
	ErrInvalidName       = errors.New("trip name must be 1-120 characters after trimming")
	ErrInvalidVersion    = errors.New("trip version must be >= 1")
	ErrUnknownStatus     = errors.New("unknown trip status")
	ErrUnknownEvent      = errors.New("unknown trip event")
	ErrInvalidTransition = errors.New("invalid trip transition")
)

const (
	maxIDLength   = 64
	maxNameLength = 120
)

type ID struct{ value string }

func ParseID(raw string) (ID, error) {
	if raw == "" || len(raw) > maxIDLength || strings.ContainsFunc(raw, unicode.IsSpace) {
		return ID{}, fmt.Errorf("%w: %q", ErrInvalidID, raw)
	}
	return ID{value: raw}, nil
}

func (id ID) String() string { return id.value }

type Name struct{ value string }

func ParseName(raw string) (Name, error) {
	trimmed := strings.TrimSpace(raw)
	length := utf8.RuneCountInString(trimmed)
	if length == 0 || length > maxNameLength {
		return Name{}, fmt.Errorf("%w: got %d characters", ErrInvalidName, length)
	}
	return Name{value: trimmed}, nil
}

func (n Name) String() string { return n.value }

type Version struct{ value int64 }

func ParseVersion(raw int64) (Version, error) {
	if raw < 1 {
		return Version{}, fmt.Errorf("%w: got %d", ErrInvalidVersion, raw)
	}
	return Version{value: raw}, nil
}

func (v Version) Int64() int64 { return v.value }

func (v Version) next() Version { return Version{value: v.value + 1} }

func ParseStatus(raw string) (Status, error) {
	return parseMember(raw, Statuses(), ErrUnknownStatus)
}

func ParseEvent(raw string) (Event, error) {
	return parseMember(raw, Events(), ErrUnknownEvent)
}

func parseMember[T ~string](raw string, members []T, sentinel error) (T, error) {
	if !slices.Contains(members, T(raw)) {
		return "", fmt.Errorf("%w: %q", sentinel, raw)
	}
	return T(raw), nil
}

type Trip struct {
	id      ID
	name    Name
	status  Status
	version Version
}

func New(id ID, name Name) Trip {
	return Trip{id: id, name: name, status: InitialStatus, version: Version{value: 1}}
}

func Rehydrate(id ID, name Name, status Status, version Version) Trip {
	return Trip{id: id, name: name, status: status, version: version}
}

func (t Trip) ID() ID           { return t.id }
func (t Trip) Name() Name       { return t.name }
func (t Trip) Status() Status   { return t.status }
func (t Trip) Version() Version { return t.version }

func (t Trip) Apply(e Event) (Trip, error) {
	to, ok := next(t.status, e)
	if !ok {
		return t, fmt.Errorf("%w: cannot %s a %s trip", ErrInvalidTransition, e, t.status)
	}
	return Trip{id: t.id, name: t.name, status: to, version: t.version.next()}, nil
}

func (t Trip) AvailableEvents() []Event {
	return slices.DeleteFunc(Events(), func(e Event) bool {
		_, ok := next(t.status, e)
		return !ok
	})
}
