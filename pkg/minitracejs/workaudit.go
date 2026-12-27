package minitracejs

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/dop251/goja"
	"github.com/go-go-golems/go-minitrace/pkg/workaudit"
)

func workauditObject(vm *goja.Runtime) *goja.Object {
	obj := vm.NewObject()
	data := map[string]json.RawMessage{"version": json.RawMessage("1")}
	records := workaudit.Records{}
	overrides := []string{}
	digest := ""
	var documentation goja.Value
	fail := func(err error) { panic(vm.NewGoError(err)) }
	encode := func(v goja.Value) []byte {
		if v == nil || goja.IsUndefined(v) || goja.IsNull(v) {
			fail(fmt.Errorf("workaudit expects JSON data, not null/undefined"))
		}
		raw, err := json.Marshal(v.Export())
		if err != nil {
			fail(err)
		}
		return raw
	}
	for _, key := range []string{"claims", "processes", "profile", "commands", "runs"} {
		_ = obj.Set(key, func(v goja.Value) *goja.Object {
			data[key] = encode(v)
			overrides = append(overrides, key)
			return obj
		})
	}
	_ = obj.Set("records", func(v goja.Value) *goja.Object {
		var next workaudit.Records
		if err := workaudit.DecodeStrict(encode(v), &next); err != nil {
			fail(err)
		}
		records = next
		return obj
	})
	_ = obj.Set("doc", func(v goja.Value) *goja.Object {
		documentation = v
		return obj
	})
	_ = obj.Set("load", func(path string) *goja.Object {
		f, err := os.Open(path)
		if err != nil {
			fail(err)
		}
		defer func() { _ = f.Close() }()
		raw, err := io.ReadAll(io.LimitReader(f, workaudit.MaxManifestBytes+1))
		if err != nil {
			fail(err)
		}
		if _, err = workaudit.Decode(raw); err != nil {
			fail(err)
		}
		next := map[string]json.RawMessage{}
		if err = json.Unmarshal(raw, &next); err != nil {
			fail(err)
		}
		sum := sha256.Sum256(raw)
		digest = hex.EncodeToString(sum[:])
		data, overrides = next, []string{}
		return obj
	})
	_ = obj.Set("build", func() goja.Value {
		raw, err := json.Marshal(data)
		if err != nil {
			fail(err)
		}
		manifest, err := workaudit.Decode(raw)
		if err != nil {
			fail(err)
		}
		report, err := workaudit.Analyze(manifest, records)
		if err != nil {
			fail(err)
		}
		raw, err = json.Marshal(report)
		if err != nil {
			fail(err)
		}
		result := map[string]any{}
		if err = json.Unmarshal(raw, &result); err != nil {
			fail(err)
		}
		result["provenance"] = map[string]any{
			"manifest_sha256": digest, "overrides": append([]string{}, overrides...),
			"profile_declared": manifest.Profile != nil,
			"record_inventory": "supplied by caller; CLI uses archive queries",
		}
		if documentation != nil {
			doc := documentation
			if fn, ok := goja.AssertFunction(doc); ok {
				doc, err = fn(goja.Undefined(), vm.ToValue(map[string]any{
					"claim_count": len(report.Claims), "process_count": len(report.Processes),
				}))
				if err != nil {
					fail(err)
				}
			}
			var value any
			if err = json.Unmarshal(encode(doc), &value); err != nil {
				fail(err)
			}
			result["documentation"] = value
		}
		return vm.ToValue(result)
	})
	return obj
}
