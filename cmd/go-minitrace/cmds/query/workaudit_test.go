package query

import (
	"context"
	"encoding/json"
	"math"
	"path/filepath"
	"testing"

	"github.com/go-go-golems/glazed/pkg/cmds/runner"
	"github.com/go-go-golems/go-minitrace/pkg/minitrace"
	minitracecmd "github.com/go-go-golems/go-minitrace/pkg/minitracecmd"
)

func TestEmbeddedWorkauditAccountingAndWindow(t *testing.T) {
	s := minitrace.BuildSessionSkeleton("audit-fixture", "claude-code", "fixture", "test")
	integer := func(v int) *int { return &v }
	for i, output := range []int{40, 80, 80} {
		ts := "2026-12-26T10:00:00Z"
		turn := minitrace.BuildTurn(i, &ts, "assistant", nil, "Finished the build")
		turn.Model = stringPtr("model-fixture")
		turn.Usage = &minitrace.Usage{OutputTokens: integer(output)}
		id := "msg-A"
		if i == 2 {
			id = "msg-B"
		}
		turn.FrameworkMetadata = map[string]any{
			"message_id": id, "reasoning_effort": "high",
		}
		s.Turns = append(s.Turns, turn)
	}
	for i, command := range []string{
		"go test ./...", "go test ./pkg/...",
		"pgrep -f 'go test ./...'; sleep 5",
	} {
		duration := 30000
		start := "2026-12-26T10:00:00Z"
		if i == 1 {
			start = "2026-12-26T10:00:20Z"
		}
		s.ToolCalls = append(s.ToolCalls, minitrace.ToolCall{
			ID: []string{"a", "b", "c"}[i], ToolName: "Bash",
			Timestamp: &start, EmittingTurnIndex: integer(i),
			Input:  minitrace.ToolCallInput{Command: &command},
			Output: minitrace.ToolCallOutput{DurationMS: &duration},
		})
	}
	// A blocked invocation must not inflate measured execution time.
	blocked := s.ToolCalls[0]
	blocked.ID = "blocked"
	blocked.Output.Reason = "hook_blocked"
	s.ToolCalls = append(s.ToolCalls, blocked)
	root := t.TempDir()
	if _, err := minitrace.WriteSession(&s, root); err != nil {
		t.Fatal(err)
	}
	catalog, err := minitracecmd.LoadEmbeddedCatalog()
	if err != nil {
		t.Fatal(err)
	}
	command := catalog.ByName["workload"]
	if command == nil {
		t.Fatal("workload not embedded")
	}
	glaze, err := NewMinitraceCatalogGlazeCommand(command, catalog)
	if err != nil {
		t.Fatal(err)
	}
	cacheDir := t.TempDir()
	for i := 0; i < 2; i++ {
		vals, err := runner.ParseCommandValues(glaze,
			runner.WithValuesForSections(map[string]map[string]interface{}{
				QueryRuntimeSectionSlug: {
					"archive-glob": []string{filepath.Join(root, "active", "*", "*.minitrace.json")},
					"cache-dir":    cacheDir,
				},
				"auditopts": {"since": "2026-12-26T10:00:00Z",
					"until": "2026-12-26T10:00:40Z"},
			}))
		if err != nil {
			t.Fatal(err)
		}
		gp := &captureProcessor{}
		if err := glaze.RunIntoGlazeProcessor(context.Background(), vals, gp); err != nil {
			t.Fatal(err)
		}
		if len(gp.rows) != 1 {
			t.Fatalf("rows: %d", len(gp.rows))
		}
		data, err := json.Marshal(rowToMap(gp.rows[0]))
		if err != nil {
			t.Fatal(err)
		}
		var result struct {
			Totals struct{ Calls, Output float64 }
			Cache  struct {
				Hit         bool
				Performance struct {
					ImportMS   float64 `json:"importMs"`
					QueryCount int     `json:"queryCount"`
				}
			}
			HeuristicRows int
			ToolStats     map[string]struct {
				Calls, Blocked int
				Union          float64 `json:"union_hours"`
				Sum            float64 `json:"elapsed_hours"`
			}
		}
		if err := json.Unmarshal(data, &result); err != nil {
			t.Fatal(err)
		}
		if result.Totals.Calls != 2 || result.Totals.Output != 160 || result.HeuristicRows != 0 {
			t.Fatalf("bad ledger: %s", data)
		}
		v := result.ToolStats["validation"]
		if v.Calls != 3 || v.Blocked != 1 || math.Abs(v.Union*3600-40) > .001 || math.Abs(v.Sum*3600-50) > .001 {
			t.Fatalf("bad intervals: %+v", v)
		}
		if result.ToolStats["waiting-and-monitoring"].Calls != 1 {
			t.Fatalf("poll misclassified: %s", data)
		}
		if result.Cache.Hit != (i == 1) || result.Cache.Performance.QueryCount == 0 {
			t.Fatalf("bad cache diagnostics: %s", data)
		}
		if i == 1 && result.Cache.Performance.ImportMS != 0 {
			t.Fatal("warm import")
		}
	}
}
