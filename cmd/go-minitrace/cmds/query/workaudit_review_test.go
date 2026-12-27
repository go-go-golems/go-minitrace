package query

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-go-golems/glazed/pkg/cmds/runner"
	"github.com/go-go-golems/go-minitrace/pkg/minitrace"
	"github.com/go-go-golems/go-minitrace/pkg/minitracecmd"
	"github.com/go-go-golems/go-minitrace/pkg/workaudit"
)

func runReviewCommand(t *testing.T, name string, sections map[string]map[string]interface{}) ([]byte, error) {
	t.Helper()
	catalog, err := minitracecmd.LoadEmbeddedCatalog()
	if err != nil {
		t.Fatal(err)
	}
	cmd := catalog.ByName[name]
	if cmd == nil {
		t.Fatalf("missing command %s", name)
	}
	glaze, err := NewMinitraceCatalogGlazeCommand(cmd, catalog)
	if err != nil {
		t.Fatal(err)
	}
	vals, err := runner.ParseCommandValues(glaze, runner.WithValuesForSections(sections))
	if err != nil {
		t.Fatal(err)
	}
	gp := &captureProcessor{}
	err = glaze.RunIntoGlazeProcessor(context.Background(), vals, gp)
	if err != nil {
		return nil, err
	}
	if len(gp.rows) != 1 {
		t.Fatalf("rows: %d", len(gp.rows))
	}
	data, err := json.Marshal(rowToMap(gp.rows[0]))
	return data, err
}

func TestReviewResolvesArchiveReferences(t *testing.T) {
	root := t.TempDir()
	session := minitrace.BuildSessionSkeleton("review-fixture", "claude-code", "fixture", "test")
	ts := "2026-12-26T10:00:00Z"
	session.Turns = append(session.Turns, minitrace.BuildTurn(0, &ts, "assistant", nil, "Done"))
	session.ToolCalls = append(session.ToolCalls, minitrace.ToolCall{ID: "tool-a", ToolName: "Bash", Timestamp: &ts})
	if _, err := minitrace.WriteSession(&session, root); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(t.TempDir(), "review.json")
	content := `{"version":1,"claims":[{"id":"c","statement":"ready","refs":[{"kind":"turn","session_id":"review-fixture","turn_index":0},{"kind":"tool","session_id":"review-fixture","tool_id":"tool-a"},{"kind":"enabled","locator":"review/enabled.json"}]}]}`
	if err := os.WriteFile(manifest, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	for _, archives := range []bool{false, true} {
		runtime := map[string]interface{}{"cache-mode": "none"}
		if archives {
			runtime["archive-glob"] = []string{filepath.Join(root, "active", "*", "*.minitrace.json")}
		}
		data, err := runReviewCommand(t, "review", map[string]map[string]interface{}{
			QueryRuntimeSectionSlug: runtime, "reviewopts": {"manifest": manifest, "resolve-archives": archives},
		})
		if err != nil {
			t.Fatal(err)
		}
		var report workaudit.Report
		if err = json.Unmarshal(data, &report); err != nil {
			t.Fatal(err)
		}
		expected := "missing"
		if archives {
			expected = "resolved"
		}
		if report.Claims[0].Links[0].Status != expected || report.Claims[0].Links[1].Status != expected || report.Claims[0].Links[2].Status != "declared" {
			t.Fatalf("bad evidence states: %s", data)
		}
	}
	// The manifest cannot supply its own archive inventory.
	if err := os.WriteFile(manifest, []byte(`{"version":1,"records":{"turns":[]}}`), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := runReviewCommand(t, "review", map[string]map[string]interface{}{"reviewopts": {"manifest": manifest}})
	if err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("expected strict manifest error: %v", err)
	}
}

func TestWorkloadNamedProfile(t *testing.T) {
	root := t.TempDir()
	s := minitrace.BuildSessionSkeleton("profile-fixture", "claude-code", "fixture", "test")
	ts := "2026-12-26T10:00:00Z"
	for i, text := range []string{"custom-runner", "unrecognized", strings.Repeat("x", 12001)} {
		s.ToolCalls = append(s.ToolCalls, minitrace.ToolCall{ID: []string{"a", "b", "c"}[i], ToolName: "Bash", Timestamp: &ts,
			Input: minitrace.ToolCallInput{Command: &text}})
	}
	if _, err := minitrace.WriteSession(&s, root); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "profile.json")
	profile := `{"version":1,"profile":{"name":"fixture","version":2,"rules":[{"id":"custom","pattern":"^custom-runner$","category":"validation"},{"id":"x","pattern":"^x","category":"build"}],"fixtures":[{"command":"custom-runner","expected":"validation"}]}}`
	if err := os.WriteFile(path, []byte(profile), 0600); err != nil {
		t.Fatal(err)
	}
	sections := map[string]map[string]interface{}{
		QueryRuntimeSectionSlug: {"cache-mode": "none", "archive-glob": []string{filepath.Join(root, "active", "*", "*.minitrace.json")}},
		"auditopts":             {"profile-file": path},
	}
	data, err := runReviewCommand(t, "workload", sections)
	if err != nil {
		t.Fatal(err)
	}
	var report struct {
		ToolStats      map[string]struct{ Calls int }
		Classification struct {
			Profile   workaudit.Profile
			Truncated int `json:"profile_truncated"`
		}
	}
	if err = json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	if report.ToolStats["validation"].Calls != 1 || report.ToolStats["unknown"].Calls != 2 || report.Classification.Profile.Version != 2 || report.Classification.Truncated != 1 {
		t.Fatalf("profile was not applied: %s", data)
	}
	if err = os.WriteFile(path, []byte(`{"version":1}`), 0600); err != nil {
		t.Fatal(err)
	}
	_, err = runReviewCommand(t, "workload", sections)
	if err == nil || !strings.Contains(err.Error(), "explicit profile") {
		t.Fatalf("missing explicit profile: %v", err)
	}
}
