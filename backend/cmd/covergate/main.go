package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type Policy struct {
	Module   string             `json:"module"`
	Exclude  []string           `json:"exclude"`
	Total    float64            `json:"total"`
	Packages map[string]float64 `json:"packages"`
}

type tally struct{ covered, total int }

func (t tally) percent() float64 {
	if t.total == 0 {
		return 100
	}
	return 100 * float64(t.covered) / float64(t.total)
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: covergate <policy.json> <coverage.out>")
		os.Exit(2)
	}
	report, err := run(os.Args[1], os.Args[2])
	fmt.Print(report)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(policyPath, profilePath string) (string, error) {
	rawPolicy, err := os.ReadFile(policyPath)
	if err != nil {
		return "", err
	}
	var policy Policy
	if err := json.Unmarshal(rawPolicy, &policy); err != nil {
		return "", fmt.Errorf("parse policy: %w", err)
	}
	profile, err := os.Open(profilePath)
	if err != nil {
		return "", err
	}
	defer func() { _ = profile.Close() }()
	byPkg, err := Tally(profile, policy)
	if err != nil {
		return "", err
	}
	return Evaluate(byPkg, policy)
}

type block struct {
	file  string
	pos   string
	stmts int
	hit   bool
}

func Tally(r io.Reader, policy Policy) (map[string]tally, error) {
	excludes := make([]*regexp.Regexp, 0, len(policy.Exclude))
	for _, pattern := range policy.Exclude {
		re, err := regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("exclude pattern %q: %w", pattern, err)
		}
		excludes = append(excludes, re)
	}
	blocks := map[string]block{}
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "mode:") || line == "" {
			continue
		}
		b, err := parseLine(line)
		if err != nil {
			return nil, err
		}
		key := b.file + ":" + b.pos
		b.hit = b.hit || blocks[key].hit
		blocks[key] = b
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	byPkg := map[string]tally{}
	for _, b := range blocks {
		rel := strings.TrimPrefix(b.file, policy.Module+"/")
		if slices.ContainsFunc(excludes, func(re *regexp.Regexp) bool { return re.MatchString(rel) }) {
			continue
		}
		pkg := path.Dir(rel)
		t := byPkg[pkg]
		t.total += b.stmts
		if b.hit {
			t.covered += b.stmts
		}
		byPkg[pkg] = t
	}
	return byPkg, nil
}

func parseLine(line string) (block, error) {
	fileAndPos, rest, ok := strings.Cut(line, " ")
	file, pos, okPos := strings.Cut(fileAndPos, ":")
	fields := strings.Fields(rest)
	if !ok || !okPos || len(fields) != 2 {
		return block{}, fmt.Errorf("malformed coverage line %q", line)
	}
	stmts, errStmts := strconv.Atoi(fields[0])
	count, errCount := strconv.Atoi(fields[1])
	if err := errors.Join(errStmts, errCount); err != nil {
		return block{}, fmt.Errorf("malformed coverage line %q: %w", line, err)
	}
	return block{file: file, pos: pos, stmts: stmts, hit: count > 0}, nil
}

func Evaluate(byPkg map[string]tally, policy Policy) (string, error) {
	var report strings.Builder
	var failures []error
	sum := tally{}
	names := slices.Sorted(func(yield func(string) bool) {
		for k := range byPkg {
			if !yield(k) {
				return
			}
		}
	})
	for _, name := range names {
		t := byPkg[name]
		sum.covered += t.covered
		sum.total += t.total
		fmt.Fprintf(&report, "%-55s %6.1f%%\n", name, t.percent())
	}
	for pkg, min := range policy.Packages {
		t, ok := byPkg[pkg]
		if !ok {
			failures = append(failures, fmt.Errorf("policy names package %s but it has no coverage data", pkg))
			continue
		}
		if t.percent() < min {
			failures = append(failures, fmt.Errorf("%s coverage %.1f%% < required %.1f%%", pkg, t.percent(), min))
		}
	}
	fmt.Fprintf(&report, "%-55s %6.1f%%\n", "TOTAL", sum.percent())
	if sum.percent() < policy.Total {
		failures = append(failures, fmt.Errorf("total coverage %.1f%% < required %.1f%%", sum.percent(), policy.Total))
	}
	return report.String(), errors.Join(failures...)
}
