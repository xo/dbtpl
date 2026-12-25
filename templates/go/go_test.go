//go:build dbtpl

package gotpl

import (
	"testing"

	xo "github.com/xo/dbtpl/types"
)

// TestTypesOnly checks that a schema keeps the types of its rows and loses
// everything that the template writes a func for.
func TestTypesOnly(t *testing.T) {
	t.Parallel()
	id := xo.Field{Name: "id", IsPrimary: true}
	in := xo.Schema{
		Enums: []xo.Enum{{Name: "kind"}},
		Procs: []xo.Proc{{Name: "p"}},
		Tables: []xo.Table{{
			Name:        "book",
			Columns:     []xo.Field{id, {Name: "author_id", IsPrimary: true}},
			PrimaryKeys: []xo.Field{id},
			Indexes:     []xo.Index{{Name: "book_pkey"}},
			ForeignKeys: []xo.ForeignKey{{Name: "book_fkey"}},
		}},
		Views: []xo.Table{{Name: "v"}},
	}
	out := typesOnly(in)
	if len(out.Enums) != 1 || len(out.Procs) != 0 || len(out.Views) != 0 || len(out.Tables) != 1 {
		t.Fatalf("got %+v, want one enum and one table", out)
	}
	b := out.Tables[0]
	if len(b.Columns) != 2 || len(b.Indexes) != 0 || len(b.ForeignKeys) != 0 {
		t.Errorf("got %+v, want two columns, no index and no foreign key", b)
	}
	for _, c := range b.Columns {
		if c.IsPrimary {
			t.Errorf("column %s is in a key", c.Name)
		}
	}
	if !in.Tables[0].Columns[0].IsPrimary || len(in.Tables[0].Indexes) != 1 {
		t.Error("the schema that was passed changed")
	}
}
