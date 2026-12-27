package workaudit

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func ptr[T any](v T) *T { return &v }
func check(t *testing.T, ok bool) {
	t.Helper()
	if !ok {
		t.Fatal("assertion failed")
	}
}
func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func equal(t *testing.T, a, b any) {
	t.Helper()
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("got %#v, want %#v", a, b)
	}
}

func TestStrictManifest(t *testing.T) {
	for _, data := range []string{
		`null`, `{}`, `{"version":2}`, `{"version":1,"records":{}}`,
		`{"version":1} {}`, `{"version":1,"runs":[{"usage":{"output":2}}]}`,
		`{"version":1,"runs":[{"usage":{"input":null,"output":0,"cache_read":0,"cache_creation":0}}]}`,
		strings.Repeat(" ", MaxManifestBytes+1),
	} {
		_, err := Decode([]byte(data))
		check(t, err != nil)
	}
	_, err := Decode([]byte(`{"version":1}`))
	must(t, err)
}

func TestEvidenceScopeAndDeclaredLinks(t *testing.T) {
	claims := []Claim{{ID: "c", Statement: "ready", Refs: []Reference{
		{Kind: "turn", SessionID: "s", TurnIndex: ptr(0)},
		{Kind: "tool", SessionID: "other", ToolID: "same"},
		{Kind: "tool", SessionID: "s", ToolID: "same"},
		{Kind: "deployment", Locator: "review/deploy.json"},
	}}}
	r, err := Resolve(claims, Records{Turns: []TurnRecord{{"s", 0}}, Tools: []ToolRecord{{"s", "same"}}})
	must(t, err)
	equal(t, []string{r[0].Links[0].Status, r[0].Links[1].Status, r[0].Links[2].Status, r[0].Links[3].Status},
		[]string{"resolved", "missing", "resolved", "declared"})
	_, err = Resolve(append(claims, claims[0]), Records{})
	check(t, err != nil)
	claims[0].Refs[0].Locator = "ambiguous"
	_, err = Resolve(claims, Records{})
	check(t, err != nil)
}

func event(id, kind string, sec int) Event {
	return Event{ID: id, SessionID: "s", ProcessID: "42", RunID: "launch1",
		At: fmt.Sprintf("2026-12-26T00:00:%02dZ", sec), Kind: kind, Source: "fixture"}
}

func TestLifecycleObservations(t *testing.T) {
	events := []Event{event("exit", "exit", 10), event("start", "start", 0),
		event("wait", "wait-start", 2), event("poll", "poll", 4), event("end", "wait-end", 7)}
	events[0].ExitCode = ptr(0)
	r, err := Lifecycles(events)
	must(t, err)
	equal(t, *r[0].LifetimeMS, 10000.0)
	equal(t, r[0].WaitMS, 5000.0)
	equal(t, *r[0].NonWaitMS, 5000.0)
	equal(t, r[0].Polls, 1)
	equal(t, *r[0].ExitCode, 0)
	e := event("start", "start", 20)
	e.RunID = "launch2"
	r, err = Lifecycles(append(events, e))
	must(t, err)
	equal(t, len(r), 2)
	check(t, r[1].LifetimeMS == nil)
	equal(t, r[1].State, "running")
	r, err = Lifecycles([]Event{event("exit", "exit", 10)})
	must(t, err)
	check(t, r[0].LifetimeMS == nil)
	check(t, r[0].ExitCode == nil)
	r, err = Lifecycles([]Event{event("s", "start", 0), event("w", "wait-start", 2), event("e", "exit", 10)})
	must(t, err)
	equal(t, r[0].WaitMS, 8000.0)
	check(t, !r[0].OpenWait)
	r, err = Lifecycles([]Event{event("s", "start", 0), event("w", "wait-start", 2)})
	must(t, err)
	check(t, r[0].OpenWait)
	check(t, r[0].NonWaitMS == nil)
}

func TestLifecycleRejectsContradictions(t *testing.T) {
	for _, events := range [][]Event{
		{event("same", "start", 0), event("same", "poll", 1)},
		{event("a", "start", 0), event("b", "start", 1)},
		{event("a", "wait-start", 0), event("b", "wait-start", 1)},
		{event("a", "wait-end", 0)},
		{event("a", "exit", 0), event("b", "poll", 1)},
		{event("a", "unknown", 0)},
		{{ID: "a"}},
	} {
		_, err := Lifecycles(events)
		check(t, err != nil)
	}
	e := event("bad", "start", 0)
	e.At = "2026-12-26T00:00:00"
	_, err := Lifecycles([]Event{e})
	check(t, err != nil)
}

func TestProfiles(t *testing.T) {
	p := Profile{Name: "go", Version: 1, Rules: []Rule{
		{ID: "test", Pattern: `^go test`, Category: "validation"},
		{ID: "go", Pattern: `^go`, Category: "go-command"},
	}, Fixtures: []Fixture{{Command: "go test ./...", Expected: "validation"}}}
	r, err := Classify(p, []Command{{ID: "a", Command: "go test ./..."}, {ID: "b", Command: "unrecognized"}})
	must(t, err)
	check(t, r[0].Ambiguous)
	equal(t, r[0].Matches, []string{"test", "go"})
	equal(t, r[1].Category, "unknown")
	p.Fixtures[0].Expected = "build"
	_, err = Classify(p, nil)
	check(t, err != nil)
	p.Fixtures = nil
	p.Rules[0].Pattern = "["
	_, err = Classify(p, nil)
	check(t, err != nil)
	p.Rules[0].Pattern = "go"
	p.Rules[1].ID = "test"
	_, err = Classify(p, nil)
	check(t, err != nil)
	_, err = Classify(DefaultProfile(), []Command{{ID: "a"}, {ID: "a"}})
	check(t, err != nil)
}

func run(id, role string, elapsed float64) Run {
	return Run{ID: id, Pair: "p", Role: role, Task: "task", Acceptance: "pixels match",
		Environment: "fixture", Boundary: "whole-response", Source: "fixture",
		Model: "model", Effort: "high", Accepted: ptr(true), ElapsedMS: ptr(elapsed),
		Usage: &Usage{Input: 2, Output: 20, CacheRead: 30, CacheCreation: 40}}
}

func TestMatchedComparisons(t *testing.T) {
	a, b := run("a", "baseline", 100), run("b", "candidate", 50)
	b.Accepted = ptr(false)
	b.Usage.Output = 10
	r, err := Compare([]Run{b, a})
	must(t, err)
	check(t, r[0].Comparable)
	equal(t, *r[0].ElapsedRatio, 0.5)
	equal(t, r[0].UsageDelta.Output, -10.0)
	check(t, !*r[0].Runs[0].Accepted)
	a.ElapsedMS = ptr(0.0)
	r, err = Compare([]Run{a, b})
	must(t, err)
	check(t, r[0].ElapsedRatio == nil)
	b.Environment = "different"
	r, err = Compare([]Run{a, b})
	must(t, err)
	check(t, !r[0].Comparable)
	equal(t, r[0].Reasons, []string{"missing or mismatched environment"})
	check(t, r[0].UsageDelta == nil)
	b.Environment = a.Environment
	b.Accepted = nil
	r, err = Compare([]Run{a, b})
	must(t, err)
	equal(t, r[0].Reasons, []string{"missing acceptance outcome"})
	r, err = Compare([]Run{a})
	must(t, err)
	check(t, !r[0].Comparable)
	b.Usage.Output = -1
	_, err = Compare([]Run{a, b})
	check(t, err != nil)
}
