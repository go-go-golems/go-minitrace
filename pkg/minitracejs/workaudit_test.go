package minitracejs

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dop251/goja"
	"github.com/go-go-golems/go-minitrace/pkg/workaudit"
)

func TestWorkauditFluentBuilder(t *testing.T) {
	vm := goja.New()
	if err := vm.Set("audit", func() *goja.Object { return workauditObject(vm) }); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "review.json")
	if err := os.WriteFile(path, []byte(`{"version":1,"claims":[{"id":"c","statement":"ready","refs":[{"kind":"turn","session_id":"s","turn_index":0}]}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := vm.Set("path", path); err != nil {
		t.Fatal(err)
	}
	_, err := vm.RunString(`
 const b = audit().load(path).records({turns:[{session_id:'s',turn_index:0}],tools:[]})
   .commands([{id:'a',command:'unrecognized'}])
   .doc(s => ({claims:s.claim_count}));
 const a=b.build();
 if (a.claims[0].links[0].status!=='resolved') throw Error('resolution');
 if(a.classifications[0].category!=='unknown') throw Error('unknown');
 if(a.documentation.claims!==1) throw Error('doc callback');
 if(a.provenance.manifest_sha256.length!==64) throw Error('digest');
 if(a.provenance.overrides.join(',')!=='commands') throw Error('override');
 b.claims([]).doc({changed:true});
 if(b.build().claims.length!==0 || a.claims.length!==1) throw Error('snapshot');
 b.load(path);
 if(b.build().provenance.overrides.length!==0) throw Error('load reset');
 `)
	if err != nil {
		t.Fatal(err)
	}
	for _, script := range []string{
		`audit().commands(null).build()`,
		`audit().profile({name:'p',version:1,rules:[],typo:1}).build()`,
		`audit().doc(() => {throw Error('doc failure')}).build()`,
	} {
		if _, err = vm.RunString(script); err == nil {
			t.Fatalf("accepted invalid script: %s", script)
		}
	}
	// File size is bounded before the full input can be allocated.
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = f.Truncate(workaudit.MaxManifestBytes + 1); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = vm.RunString(`audit().load(path)`); err == nil {
		t.Fatal("accepted oversized manifest")
	}
}
