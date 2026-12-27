package minitracejs

import (
	"context"
	"testing"
)

func TestRuntimeCachePolicyAndPerformance(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	closes := 0
	makeBuilder := func(mode, text string) *DBBuilder {
		b := NewDBBuilderWithRuntime(ctx, RuntimeSettings{
			CacheMode: mode, CacheDir: dir,
			OnDBClose: func(info DBCacheInfo) { closes++ },
		})
		b.autoConvert = true
		b.addContent(piSessionJSONL("cache-runtime", text), "session.jsonl")
		return b
	}
	for i := 0; i < 2; i++ {
		h, err := makeBuilder("disk", "same").Build()
		if err != nil {
			t.Fatal(err)
		}
		_, err = h.QueryResult(ctx, "SELECT session_id FROM sessions ORDER BY session_id")
		if err != nil {
			t.Fatal(err)
		}
		ci := h.CacheInfo()
		if ci.Hit != (i == 1) {
			t.Fatalf("run %d: %+v", i, ci)
		}
		if ci.Performance.QueryCount != 1 || ci.Performance.BuildMS <= 0 {
			t.Fatalf("missing performance: %+v", ci.Performance)
		}
		if i == 1 && ci.Performance.ImportMS != 0 {
			t.Fatalf("warm import: %+v", ci.Performance)
		}
		if i == 0 && ci.Performance.ImportMS <= 0 {
			t.Fatal(ci)
		}
		if err := h.Close(); err != nil {
			t.Fatal(err)
		}
		_ = h.Close()
	}
	if closes != 2 {
		t.Fatalf("close callbacks = %d", closes)
	}
	h, err := makeBuilder("disk", "changed").Build()
	if err != nil {
		t.Fatal(err)
	}
	if h.CacheInfo().Hit {
		t.Fatal("changed content reused old cache")
	}
	_ = h.Close()
	b := makeBuilder("auto", "same")
	b.applyCacheMode("none")
	h, err = b.Build()
	if err != nil {
		t.Fatal(err)
	}
	if h.CacheInfo().Mode != "none" || h.CacheInfo().Path != "" {
		t.Fatal("explicit none ignored")
	}
	_ = h.Close()
	if NewDBBuilder(ctx).cacheMode != "none" {
		t.Fatal("standalone library became persistent")
	}
}
