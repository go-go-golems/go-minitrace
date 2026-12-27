package claudecode

import "testing"

func TestResponseIdentityUsageAndEffort(t *testing.T) {
	record := func(id string, output int) map[string]any {
		return map[string]any{
			"type": "assistant", "timestamp": "2026-12-26T12:00:00Z",
			"uuid": "record", "requestId": "request",
			"effort": "high", "perTurnEffort": "medium",
			"message": map[string]any{
				"id": id, "model": "claude-fixture",
				"content": []any{map[string]any{"type": "text", "text": "Done"}},
				"usage": map[string]any{
					"input_tokens": 2, "output_tokens": output,
					"cache_read_input_tokens":     100,
					"cache_creation_input_tokens": 10,
				},
			},
		}
	}
	s, err := ConvertRecords([]map[string]any{
		record("msg-A", 40), record("msg-A", 80),
		record("msg-B", 80), record("", 5),
	}, "identity-fixture", "/tmp/identity-fixture.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Turns) != 4 {
		t.Fatalf("lost records: %d", len(s.Turns))
	}
	if got := *s.Metrics.TotalOutputTokens; got != 165 {
		t.Fatalf("output = %d, want 165", got)
	}
	if got := *s.Metrics.TotalCacheReadTokens; got != 300 {
		t.Fatalf("cache reads = %d, want 300", got)
	}
	m := s.Turns[0].FrameworkMetadata.(map[string]any)
	for k, want := range map[string]string{
		"message_id": "msg-A", "record_uuid": "record",
		"request_id": "request", "effort": "high",
		"per_turn_effort": "medium", "reasoning_effort": "medium",
	} {
		if m[k] != want {
			t.Fatalf("%s = %v, want %s", k, m[k], want)
		}
	}
	if got := *s.Turns[0].Usage.OutputTokens; got != 40 {
		t.Fatalf("turn usage changed: %d", got)
	}
	m = claudeTurnMetadata(map[string]any{"effort": "xhigh"}, nil).(map[string]any)
	if m["reasoning_effort"] != "xhigh" {
		t.Fatal(m)
	}
	if m := claudeTurnMetadata(map[string]any{}, nil); m != nil {
		t.Fatalf("invented metadata: %v", m)
	}
}
