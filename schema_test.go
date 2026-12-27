package udev

import (
	"os"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/opencharly/spec/schemacompose"
)

// TestUdevSubcommandIsACommandTable validates the schema the way core's definedCommand reads it: the
// plugin module composed with the spec schema, #UdevSubcommand unified with spec's #CommandTable form
// (D-SCH-10, D-CLI-8), with every row the udev command serves.
func TestUdevSubcommandIsACommandTable(t *testing.T) {
	ctx := cuecontext.New()
	schema, err := schemacompose.ServedSchema(ctx, os.DirFS("."), "schema")
	if err != nil {
		t.Fatal(err)
	}
	forms, err := schemacompose.ServedText(ctx, "import \"github.com/opencharly/spec/schema\"\n\ntable: schema.#CommandTable\n")
	if err != nil {
		t.Fatal(err)
	}
	defined := schema.LookupPath(cue.ParsePath("#UdevSubcommand"))
	if !defined.Exists() {
		t.Fatal("the module does not define #UdevSubcommand")
	}
	if err := defined.Unify(forms.LookupPath(cue.ParsePath("table"))).Validate(); err != nil {
		t.Fatalf("#UdevSubcommand is no #CommandTable: %v", err)
	}
	for _, row := range []string{"generate", "install", "remove", "status"} {
		if !defined.LookupPath(cue.ParsePath(row)).Exists() {
			t.Errorf("row %q is missing", row)
		}
		// The argument of a row is closed (D-PAT-1): it declares no field, so an undeclared one is refused.
		argument := schema.LookupPath(cue.ParsePath("#UdevSubcommand." + row + ".argument"))
		if err := argument.Unify(ctx.CompileString(`{bogus: true}`)).Validate(cue.Concrete(true)); err == nil {
			t.Errorf("the argument of %q accepted an undeclared field: the definition is not closed", row)
		}
	}
}
