package workaudit

import (
	"fmt"
	"regexp"
)

type Rule struct {
	ID       string `json:"id"`
	Pattern  string `json:"pattern"`
	Category string `json:"category"`
}
type Fixture struct {
	Command  string `json:"command"`
	Expected string `json:"expected"`
}
type Profile struct {
	Name     string    `json:"name"`
	Version  int       `json:"version"`
	Rules    []Rule    `json:"rules"`
	Fixtures []Fixture `json:"fixtures,omitempty"`
}
type Command struct {
	ID        string `json:"id"`
	Command   string `json:"command"`
	Truncated bool   `json:"truncated,omitempty"`
}
type Classification struct {
	ID        string   `json:"id"`
	Command   string   `json:"command"`
	Category  string   `json:"category"`
	Matches   []string `json:"matches"`
	Ambiguous bool     `json:"ambiguous"`
	Truncated bool     `json:"truncated"`
}

func DefaultProfile() Profile {
	return Profile{Name: "builtin-shell", Version: 1, Rules: []Rule{
		{ID: "monitor", Pattern: `^\s*(pgrep|tail|sleep)\b`, Category: "monitoring"},
		{ID: "test", Pattern: `^\s*(go test|pytest|ctest|cargo test|npm test|pnpm test)\b`, Category: "validation"},
		{ID: "build", Pattern: `^\s*(go build|cargo build|make|ninja)\b`, Category: "build"},
	}, Fixtures: []Fixture{{Command: "pgrep go test", Expected: "monitoring"}}}
}

func Classify(p Profile, commands []Command) ([]Classification, error) {
	if p.Name == "" || p.Version < 1 {
		return nil, fmt.Errorf("profile requires name and positive version")
	}
	rules := make([]*regexp.Regexp, 0, len(p.Rules))
	seen := map[string]bool{}
	for _, r := range p.Rules {
		if r.ID == "" || seen[r.ID] || r.Category == "" || r.Category == "unknown" || r.Pattern == "" {
			return nil, fmt.Errorf("invalid or duplicate rule %q", r.ID)
		}
		seen[r.ID] = true
		re, err := regexp.Compile(r.Pattern)
		if err != nil {
			return nil, fmt.Errorf("rule %s: %w", r.ID, err)
		}
		rules = append(rules, re)
	}
	classify := func(c Command) Classification {
		r := Classification{ID: c.ID, Command: c.Command, Category: "unknown", Matches: []string{}, Truncated: c.Truncated}
		if c.Truncated {
			return r
		}
		for i, re := range rules {
			if re.MatchString(c.Command) {
				if len(r.Matches) == 0 {
					r.Category = p.Rules[i].Category
				}
				r.Matches = append(r.Matches, p.Rules[i].ID)
			}
		}
		r.Ambiguous = len(r.Matches) > 1
		return r
	}
	for i, f := range p.Fixtures {
		got := classify(Command{Command: f.Command})
		if got.Category != f.Expected {
			return nil, fmt.Errorf("profile fixture %d: got %s, want %s", i, got.Category, f.Expected)
		}
	}
	results := []Classification{}
	ids := map[string]bool{}
	for _, c := range commands {
		if c.ID == "" || ids[c.ID] {
			return nil, fmt.Errorf("command IDs must be unique and nonempty")
		}
		ids[c.ID] = true
		results = append(results, classify(c))
	}
	return results, nil
}
