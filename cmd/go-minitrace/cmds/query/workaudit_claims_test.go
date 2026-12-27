package query

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/go-go-golems/glazed/pkg/cmds/runner"
	"github.com/go-go-golems/go-minitrace/pkg/minitrace"
	minitracecmd "github.com/go-go-golems/go-minitrace/pkg/minitracecmd"
)

func TestClaimCandidatesDoNotCallChildAssignmentsOperatorFeedback(t *testing.T) {
	root := t.TempDir()
	for _, id := range []string{"parent", "child"} {
		s := minitrace.BuildSessionSkeleton(id, "claude-code", "fixture", "test")
		if id == "child" {
			s.Coordination.PredecessorSession = stringPtr("parent")
		}
		ts := "2026-12-26T10:00:00Z"
		s.Turns = []minitrace.Turn{
			minitrace.BuildTurn(0, &ts, "user", nil, "Stop testing and finish this"),
			minitrace.BuildTurn(1, &ts, "assistant", nil, "The build is finished"),
		}
		if _, err := minitrace.WriteSession(&s, root); err != nil {
			t.Fatal(err)
		}
	}
	catalog, err := minitracecmd.LoadEmbeddedCatalog()
	if err != nil {
		t.Fatal(err)
	}
	command, err := NewMinitraceCatalogGlazeCommand(catalog.ByName["claim-candidates"], catalog)
	if err != nil {
		t.Fatal(err)
	}
	vals, err := runner.ParseCommandValues(command,
		runner.WithValuesForSections(map[string]map[string]interface{}{
			QueryRuntimeSectionSlug: {
				"archive-glob": []string{filepath.Join(root, "active", "*", "*.minitrace.json")},
				"cache-mode":   "none",
			},
			"claimopts": {"since": "2026-12-26T09:00:00Z", "until": "2026-12-26T11:00:00Z"},
		}))
	if err != nil {
		t.Fatal(err)
	}
	gp := &captureProcessor{}
	if err := command.RunIntoGlazeProcessor(context.Background(), vals, gp); err != nil {
		t.Fatal(err)
	}
	if len(gp.rows) != 3 {
		t.Fatalf("expected two claims and one feedback, got %d", len(gp.rows))
	}
	for _, row := range gp.rows {
		r := rowToMap(row)
		if r["kind"] == "operator-feedback" && r["session_id"] != "parent" {
			t.Fatalf("child assignment mislabeled: %v", r)
		}
	}
}
