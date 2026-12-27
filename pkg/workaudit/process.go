package workaudit

import (
	"fmt"
	"sort"
	"time"
)

type Event struct {
	ID        string `json:"id"`
	SessionID string `json:"session_id"`
	ProcessID string `json:"process_id"`
	RunID     string `json:"run_id"`
	At        string `json:"at"`
	Kind      string `json:"kind"`
	Source    string `json:"source"`
	ExitCode  *int   `json:"exit_code,omitempty"`
}
type ProcessResult struct {
	SessionID    string   `json:"session_id"`
	ProcessID    string   `json:"process_id"`
	RunID        string   `json:"run_id"`
	State        string   `json:"state"`
	Polls        int      `json:"polls"`
	WaitMS       float64  `json:"known_wait_ms"`
	OpenWait     bool     `json:"open_wait"`
	LifetimeMS   *float64 `json:"lifetime_ms"`
	NonWaitMS    *float64 `json:"non_wait_ms"`
	ExitCode     *int     `json:"exit_code"`
	Observations []Event  `json:"observations"`
}
type processKey struct{ session, process, run string }
type timedEvent struct {
	event Event
	at    time.Time
}

func Lifecycles(events []Event) ([]ProcessResult, error) {
	groups := map[processKey][]timedEvent{}
	order := []processKey{}
	seen := map[struct {
		processKey
		id string
	}]bool{}
	for _, e := range events {
		if e.ID == "" || e.SessionID == "" || e.ProcessID == "" || e.RunID == "" || e.Source == "" {
			return nil, fmt.Errorf("process event requires id, session, process, run and source")
		}
		at, err := time.Parse(time.RFC3339Nano, e.At)
		if err != nil {
			return nil, fmt.Errorf("event %s: invalid RFC3339 timestamp", e.ID)
		}
		k := processKey{e.SessionID, e.ProcessID, e.RunID}
		id := struct {
			processKey
			id string
		}{k, e.ID}
		if seen[id] {
			return nil, fmt.Errorf("duplicate event %s", e.ID)
		}
		seen[id] = true
		if _, ok := groups[k]; !ok {
			order = append(order, k)
		}
		groups[k] = append(groups[k], timedEvent{e, at})
	}
	results := []ProcessResult{}
	for _, k := range order {
		xs := groups[k]
		sort.SliceStable(xs, func(i, j int) bool { return xs[i].at.Before(xs[j].at) })
		r := ProcessResult{SessionID: k.session, ProcessID: k.process, RunID: k.run, State: "unknown"}
		var start, wait, exit *time.Time
		for _, x := range xs {
			e, at := x.event, x.at
			if exit != nil {
				return nil, fmt.Errorf("event %s occurs after exit", e.ID)
			}
			if e.Kind != "exit" && e.ExitCode != nil {
				return nil, fmt.Errorf("exit code on non-exit event %s", e.ID)
			}
			switch e.Kind {
			case "start":
				if start != nil || len(r.Observations) > 0 {
					return nil, fmt.Errorf("late or duplicate start %s", e.ID)
				}
				start = &at
				r.State = "running"
			case "poll":
				r.Polls++
			case "wait-start":
				if wait != nil {
					return nil, fmt.Errorf("nested wait at %s", e.ID)
				}
				wait = &at
			case "wait-end":
				if wait == nil {
					return nil, fmt.Errorf("unmatched wait-end %s", e.ID)
				}
				r.WaitMS += at.Sub(*wait).Seconds() * 1000
				wait = nil
			case "exit":
				exit = &at
				r.ExitCode = e.ExitCode
				r.State = "exited"
				if wait != nil {
					r.WaitMS += at.Sub(*wait).Seconds() * 1000
					wait = nil
				}
			default:
				return nil, fmt.Errorf("unknown process event kind %q", e.Kind)
			}
			r.Observations = append(r.Observations, e)
		}
		r.OpenWait = wait != nil
		if start != nil && exit != nil {
			lifetime := exit.Sub(*start).Seconds() * 1000
			nonWait := lifetime - r.WaitMS
			r.LifetimeMS, r.NonWaitMS = &lifetime, &nonWait
		}
		results = append(results, r)
	}
	return results, nil
}
