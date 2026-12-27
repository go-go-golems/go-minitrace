package workaudit

import (
	"encoding/json"
	"fmt"
	"math"
)

type Usage struct {
	Input         float64 `json:"input"`
	Output        float64 `json:"output"`
	CacheRead     float64 `json:"cache_read"`
	CacheCreation float64 `json:"cache_creation"`
}

// Require all four components when usage is supplied: omission is not zero.
func (u *Usage) UnmarshalJSON(data []byte) error {
	type plain Usage
	var v plain
	if err := DecodeStrict(data, &v); err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	for _, key := range []string{"input", "output", "cache_read", "cache_creation"} {
		raw, ok := fields[key]
		if !ok || string(raw) == "null" {
			return fmt.Errorf("usage requires numeric %s", key)
		}
	}
	*u = Usage(v)
	return nil
}

type Run struct {
	ID          string   `json:"id"`
	Pair        string   `json:"pair"`
	Role        string   `json:"role"`
	Task        string   `json:"task"`
	Acceptance  string   `json:"acceptance"`
	Environment string   `json:"environment"`
	Boundary    string   `json:"boundary"`
	Model       string   `json:"model"`
	Effort      string   `json:"effort"`
	Source      string   `json:"source"`
	Accepted    *bool    `json:"accepted"`
	ElapsedMS   *float64 `json:"elapsed_ms"`
	Usage       *Usage   `json:"usage"`
}
type Comparison struct {
	Pair           string   `json:"pair"`
	Comparable     bool     `json:"comparable"`
	Reasons        []string `json:"reasons"`
	Runs           []Run    `json:"runs"`
	ElapsedDeltaMS *float64 `json:"elapsed_delta_ms"`
	ElapsedRatio   *float64 `json:"elapsed_ratio"`
	UsageDelta     *Usage   `json:"usage_delta"`
}

func Compare(runs []Run) ([]Comparison, error) {
	groups := map[string][]Run{}
	order := []string{}
	ids := map[string]bool{}
	for _, r := range runs {
		if r.ID == "" || r.Pair == "" || r.Source == "" || ids[r.ID] || (r.Role != "baseline" && r.Role != "candidate") {
			return nil, fmt.Errorf("run requires unique id, pair, source and baseline/candidate role")
		}
		ids[r.ID] = true
		values := []float64{}
		if r.ElapsedMS != nil {
			values = append(values, *r.ElapsedMS)
		}
		if r.Usage != nil {
			values = append(values, r.Usage.Input, r.Usage.Output, r.Usage.CacheRead, r.Usage.CacheCreation)
			for _, n := range values[len(values)-4:] {
				if math.Trunc(n) != n || n > 9007199254740991 {
					return nil, fmt.Errorf("run %s has non-exact token count", r.ID)
				}
			}
		}
		for _, n := range values {
			if n < 0 || n > 9007199254740991 || math.IsNaN(n) || math.IsInf(n, 0) {
				return nil, fmt.Errorf("run %s has invalid measurement", r.ID)
			}
		}
		if _, ok := groups[r.Pair]; !ok {
			order = append(order, r.Pair)
		}
		groups[r.Pair] = append(groups[r.Pair], r)
	}
	results := []Comparison{}
	for _, pair := range order {
		xs := groups[pair]
		c := Comparison{Pair: pair, Runs: xs, Reasons: []string{}}
		if len(xs) != 2 || xs[0].Role == xs[1].Role {
			c.Reasons = append(c.Reasons, "requires exactly one baseline and one candidate")
			results = append(results, c)
			continue
		}
		a, b := xs[0], xs[1]
		if a.Role == "candidate" {
			a, b = b, a
		}
		fields := []struct{ name, a, b string }{
			{"task", a.Task, b.Task}, {"acceptance", a.Acceptance, b.Acceptance},
			{"environment", a.Environment, b.Environment}, {"boundary", a.Boundary, b.Boundary},
		}
		for _, f := range fields {
			if f.a == "" || f.b == "" || f.a != f.b {
				c.Reasons = append(c.Reasons, "missing or mismatched "+f.name)
			}
		}
		if a.Accepted == nil || b.Accepted == nil {
			c.Reasons = append(c.Reasons, "missing acceptance outcome")
		}
		if a.ElapsedMS == nil || b.ElapsedMS == nil {
			c.Reasons = append(c.Reasons, "missing elapsed time")
		}
		if a.Usage == nil || b.Usage == nil {
			c.Reasons = append(c.Reasons, "missing usage")
		}
		c.Comparable = len(c.Reasons) == 0
		if c.Comparable {
			delta := *b.ElapsedMS - *a.ElapsedMS
			c.ElapsedDeltaMS = &delta
			if *a.ElapsedMS > 0 {
				ratio := *b.ElapsedMS / *a.ElapsedMS
				if !math.IsInf(ratio, 0) {
					c.ElapsedRatio = &ratio
				}
			}
			c.UsageDelta = &Usage{Input: b.Usage.Input - a.Usage.Input, Output: b.Usage.Output - a.Usage.Output,
				CacheRead: b.Usage.CacheRead - a.Usage.CacheRead, CacheCreation: b.Usage.CacheCreation - a.Usage.CacheCreation}
		}
		results = append(results, c)
	}
	return results, nil
}
