package archtest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const migrationsDir = "../internal/adapters/postgres/migrations"

const contractMarker = "-- tripmate:contract"

var migrationName = regexp.MustCompile(`^(\d{5})_[a-z0-9_]+\.sql$`)

func destructiveUp() map[string]*regexp.Regexp {
	return map[string]*regexp.Regexp{
		"DROP":                  regexp.MustCompile(`(?i)\bDROP\s+(TABLE|COLUMN|INDEX|CONSTRAINT|TYPE|SCHEMA|VIEW|FUNCTION)\b`),
		"RENAME":                regexp.MustCompile(`(?i)\bRENAME\b`),
		"ALTER COLUMN ... TYPE": regexp.MustCompile(`(?i)\bALTER\s+COLUMN\s+\S+\s+(SET\s+DATA\s+)?TYPE\b`),
		"SET NOT NULL":          regexp.MustCompile(`(?i)\bSET\s+NOT\s+NULL\b`),
		"TRUNCATE":              regexp.MustCompile(`(?i)\bTRUNCATE\b`),
		"DELETE":                regexp.MustCompile(`(?i)\bDELETE\s+FROM\b`),
	}
}

type migration struct {
	name string
	up   string
	down string
	raw  string
}

func splitMigration(name, raw string) (migration, error) {
	upAt := strings.Index(raw, "-- +goose Up")
	downAt := strings.Index(raw, "-- +goose Down")
	if upAt < 0 || downAt < 0 || downAt < upAt {
		return migration{}, fmt.Errorf("%s: needs '-- +goose Up' followed by '-- +goose Down'", name)
	}
	return migration{name: name, up: raw[upAt:downAt], down: raw[downAt+len("-- +goose Down"):], raw: raw}, nil
}

func hasSQL(section string) bool {
	for line := range strings.SplitSeq(section, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && !strings.HasPrefix(trimmed, "--") {
			return true
		}
	}
	return false
}

func loadMigrations(t *testing.T) []migration {
	t.Helper()
	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]migration, 0, len(entries))
	for i, e := range entries {
		m := migrationName.FindStringSubmatch(e.Name())
		if m == nil {
			t.Errorf("%s: migrations must be named NNNNN_snake_case.sql", e.Name())
			continue
		}
		if v, _ := strconv.Atoi(m[1]); v != i+1 {
			t.Errorf("%s: versions must be contiguous; expected %05d", e.Name(), i+1)
		}
		raw, err := os.ReadFile(filepath.Join(migrationsDir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		mig, err := splitMigration(e.Name(), string(raw))
		if err != nil {
			t.Error(err)
			continue
		}
		out = append(out, mig)
	}
	return out
}

func TestMigrationsAreReversible(t *testing.T) {
	for _, m := range loadMigrations(t) {
		if !hasSQL(m.down) {
			t.Errorf("%s: Down section is empty; every migration must be reversible (see docs/adr/0005-safe-upgrades-and-rollback.md)", m.name)
		}
	}
}

func TestMigrationsAreExpandOnly(t *testing.T) {
	for _, m := range loadMigrations(t) {
		if strings.Contains(m.raw, contractMarker) {
			continue
		}
		for label, re := range destructiveUp() {
			if re.MatchString(m.up) {
				t.Errorf("%s: %s in Up loses data or breaks the previous release. Use expand/contract: add the new shape now, and remove the old one in a later migration marked %q once no deployed release reads it (docs/adr/0005-safe-upgrades-and-rollback.md)", m.name, label, contractMarker)
			}
		}
	}
}
