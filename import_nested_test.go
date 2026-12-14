package outline

import (
	"reflect"
	"testing"
)

func TestPythonNestedImports(t *testing.T) {
	got, ok := Imports([]byte("def f():\n\timport os\n\tfrom .p import x\n"), "app.py")
	want := []Import{{Module: "os", Kind: ImportModule, Names: []Name{{Alias: "os"}}, Line: 2}, {Module: ".p", Kind: ImportNamed, Names: []Name{{Name: "x"}}, Line: 3}}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("Imports() = %#v, ok = %v", got, ok)
	}
}
