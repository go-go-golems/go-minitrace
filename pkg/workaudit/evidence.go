package workaudit

import "fmt"

type Reference struct {
	Kind      string `json:"kind"`
	SessionID string `json:"session_id,omitempty"`
	TurnIndex *int   `json:"turn_index,omitempty"`
	ToolID    string `json:"tool_id,omitempty"`
	Locator   string `json:"locator,omitempty"`
}
type Claim struct {
	ID        string      `json:"id"`
	Statement string      `json:"statement"`
	Refs      []Reference `json:"refs"`
}
type TurnRecord struct {
	SessionID string `json:"session_id"`
	TurnIndex int    `json:"turn_index"`
}
type ToolRecord struct {
	SessionID string `json:"session_id"`
	ToolID    string `json:"tool_id"`
}

// Records is deliberately outside Manifest. An embedding supplies its own
// provenance; the CLI populates this inventory from archive queries only.
type Records struct {
	Turns []TurnRecord `json:"turns"`
	Tools []ToolRecord `json:"tools"`
}
type Link struct {
	Reference Reference `json:"reference"`
	Status    string    `json:"status"`
}
type ClaimResult struct {
	ID        string `json:"id"`
	Statement string `json:"statement"`
	Links     []Link `json:"links"`
}

func Resolve(claims []Claim, records Records) ([]ClaimResult, error) {
	turns := map[TurnRecord]bool{}
	tools := map[ToolRecord]bool{}
	for _, r := range records.Turns {
		if r.SessionID == "" || r.TurnIndex < 0 {
			return nil, fmt.Errorf("invalid turn inventory")
		}
		turns[r] = true
	}
	for _, r := range records.Tools {
		if r.SessionID == "" || r.ToolID == "" {
			return nil, fmt.Errorf("invalid tool inventory")
		}
		tools[r] = true
	}
	results := []ClaimResult{}
	seen := map[string]bool{}
	for _, c := range claims {
		if c.ID == "" || c.Statement == "" || seen[c.ID] {
			return nil, fmt.Errorf("claim IDs must be unique and statements nonempty")
		}
		seen[c.ID] = true
		out := ClaimResult{ID: c.ID, Statement: c.Statement, Links: []Link{}}
		for _, ref := range c.Refs {
			status := "missing"
			switch ref.Kind {
			case "turn":
				if ref.SessionID == "" || ref.TurnIndex == nil || *ref.TurnIndex < 0 || ref.ToolID != "" || ref.Locator != "" {
					return nil, fmt.Errorf("claim %s: invalid turn reference", c.ID)
				}
				if turns[TurnRecord{ref.SessionID, *ref.TurnIndex}] {
					status = "resolved"
				}
			case "tool":
				if ref.SessionID == "" || ref.ToolID == "" || ref.TurnIndex != nil || ref.Locator != "" {
					return nil, fmt.Errorf("claim %s: invalid tool reference", c.ID)
				}
				if tools[ToolRecord{ref.SessionID, ref.ToolID}] {
					status = "resolved"
				}
			case "commit", "test", "deployment", "enabled":
				if ref.Locator == "" || ref.SessionID != "" || ref.ToolID != "" || ref.TurnIndex != nil {
					return nil, fmt.Errorf("claim %s: invalid external reference", c.ID)
				}
				status = "declared"
			default:
				return nil, fmt.Errorf("claim %s: unknown reference kind %q", c.ID, ref.Kind)
			}
			out.Links = append(out.Links, Link{Reference: ref, Status: status})
		}
		results = append(results, out)
	}
	return results, nil
}
