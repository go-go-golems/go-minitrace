// Package workaudit analyzes explicit review inputs without inferring
// completion, process exits, or causal effects from transcript wording.
package workaudit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

const MaxManifestBytes = 8 << 20

type Manifest struct {
	Version   int       `json:"version"`
	Claims    []Claim   `json:"claims,omitempty"`
	Processes []Event   `json:"processes,omitempty"`
	Profile   *Profile  `json:"profile,omitempty"`
	Commands  []Command `json:"commands,omitempty"`
	Runs      []Run     `json:"runs,omitempty"`
}

type Report struct {
	Version         int              `json:"version"`
	Claims          []ClaimResult    `json:"claims"`
	Processes       []ProcessResult  `json:"processes"`
	Profile         *Profile         `json:"profile,omitempty"`
	Classifications []Classification `json:"classifications"`
	Comparisons     []Comparison     `json:"comparisons"`
	Caveats         []string         `json:"caveats"`
}

// Decode rejects unknown fields, trailing JSON, oversized data and null roots.
func Decode(data []byte) (Manifest, error) {
	var m Manifest
	if len(data) > MaxManifestBytes {
		return m, fmt.Errorf("manifest exceeds 8 MiB")
	}
	if err := DecodeStrict(data, &m); err != nil {
		return m, err
	}
	if m.Version != 1 {
		return m, fmt.Errorf("manifest version must be 1")
	}
	return m, nil
}

func DecodeStrict(data []byte, target any) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return fmt.Errorf("null is not a configuration object")
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(target); err != nil {
		return err
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return fmt.Errorf("expected a single JSON value")
	}
	return nil
}

func Analyze(m Manifest, records Records) (Report, error) {
	r := Report{Version: 1, Caveats: []string{
		"Resolved means the supplied record identifier exists, not that it proves the claim.",
		"External evidence is declared, not fetched or verified.",
		"Process observations are supplied inputs, not inferred native process history.",
		"Non-wait lifetime is not measured CPU time.",
		"Matched comparisons are descriptive, not causal or automatic quality rankings.",
	}}
	if m.Version != 1 {
		return r, fmt.Errorf("manifest version must be 1")
	}
	var err error
	if r.Claims, err = Resolve(m.Claims, records); err != nil {
		return r, err
	}
	if r.Processes, err = Lifecycles(m.Processes); err != nil {
		return r, err
	}
	if m.Profile != nil || len(m.Commands) > 0 {
		p := DefaultProfile()
		if m.Profile != nil {
			p = *m.Profile
		}
		r.Profile = &p
		if r.Classifications, err = Classify(p, m.Commands); err != nil {
			return r, err
		}
	}
	if r.Comparisons, err = Compare(m.Runs); err != nil {
		return r, err
	}
	return r, nil
}
