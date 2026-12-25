//go:build dbtpl

package createdb

import (
	"slices"
	"testing"

	"github.com/xo/dbmeta"

	"github.com/xo/dbtpl/dialect"
	xo "github.com/xo/dbtpl/types"
)

// TestSortViews checks that a view comes after the views that it reads.
func TestSortViews(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name  string
		views [][2]string
		exp   []string
	}{
		{"none", nil, nil},
		{"no view reads another", [][2]string{{"a", "SELECT x FROM t"}, {"b", "SELECT y FROM t"}}, []string{"a", "b"}},
		{"plain", [][2]string{{"a", "SELECT x FROM b"}, {"b", "SELECT x FROM t"}}, []string{"b", "a"}},
		{"chain", [][2]string{{"a", "SELECT x FROM b"}, {"b", "SELECT x FROM c"}, {"c", "SELECT 1 AS x"}}, []string{"c", "b", "a"}},
		{"case", [][2]string{{"a", "select x from B"}, {"b", "SELECT 1 AS x"}}, []string{"b", "a"}},
		{"double quotes", [][2]string{{"a", `SELECT x FROM "s"."b ""1"""`}, {`b "1"`, "SELECT 1 AS x"}}, []string{`b "1"`, "a"}},
		{"backquotes", [][2]string{{"a", "select x from `s`.`b 1`"}, {"b 1", "SELECT 1 AS x"}}, []string{"b 1", "a"}},
		{"brackets", [][2]string{{"a", "SELECT x FROM [s].[b 1]"}, {"b 1", "SELECT 1 AS x"}}, []string{"b 1", "a"}},
		{"after AS and a parenthesis", [][2]string{{"a", "CREATE VIEW a AS (SELECT x FROM b)"}, {"b", "SELECT 1 AS x"}}, []string{"b", "a"}},
		{"string", [][2]string{{"a", "SELECT 'it''s b' FROM t"}, {"b", "SELECT 1"}}, []string{"a", "b"}},
		{"comments", [][2]string{{"a", "SELECT 1 -- b\n/* b */"}, {"b", "SELECT 1"}}, []string{"a", "b"}},
		{"alias", [][2]string{{"a", "SELECT x AS b FROM t"}, {"b", "SELECT 1"}}, []string{"a", "b"}},
		{"part of a name", [][2]string{{"a", "SELECT b_1 FROM ab"}, {"b", "SELECT 1"}}, []string{"a", "b"}},
		{"cycle", [][2]string{{"a", "SELECT x FROM b"}, {"b", "SELECT x FROM a"}}, []string{"b", "a"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			var views []xo.Table
			for _, v := range test.views {
				views = append(views, xo.Table{Name: v[0], Definition: v[1]})
			}
			var names []string
			for _, v := range sortViews(views) {
				names = append(names, v.Name)
			}
			if !slices.Equal(names, test.exp) {
				t.Errorf("expected %q, got %q", test.exp, names)
			}
		})
	}
}

// TestPostgresFunction checks the language and the result of a function.
func TestPostgresFunction(t *testing.T) {
	t.Parallel()
	p := dialect.For(dbmeta.PostgreSQL)
	f := &Funcs{driver: "postgres", profile: p, needsQuote: func(string) bool { return false }}
	in := xo.Field{Name: "a", Type: xo.Type{Type: "integer"}}
	r0 := xo.Field{Name: "r0", Type: xo.Type{Type: "integer"}}
	x := xo.Field{Name: "x", Type: xo.Type{Type: "integer"}}
	y := xo.Field{Name: "y", Type: xo.Type{Type: "text"}}
	for _, test := range []struct {
		name string
		proc xo.Proc
		exp  string
	}{
		{
			"no language", xo.Proc{Returns: []xo.Field{r0}},
			"CREATE FUNCTION f(a INTEGER) RETURNS INTEGER AS $$\nbody\n$$ LANGUAGE plpgsql",
		},
		{
			"sql", xo.Proc{Returns: []xo.Field{r0}, Language: "sql"},
			"CREATE FUNCTION f(a INTEGER) RETURNS INTEGER AS $$\nbody\n$$ LANGUAGE sql",
		},
		{
			"out", xo.Proc{Returns: []xo.Field{x, y}, Language: "plpgsql"},
			"CREATE FUNCTION f(a INTEGER, OUT x INTEGER, OUT y TEXT) AS $$\nbody\n$$ LANGUAGE plpgsql",
		},
		{
			"table", xo.Proc{Returns: []xo.Field{x, y}, Table: true, Language: "sql"},
			"CREATE FUNCTION f(a INTEGER) RETURNS TABLE (x INTEGER, y TEXT) AS $$\nbody\n$$ LANGUAGE sql",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			p := test.proc
			p.Type, p.Name, p.Params, p.Definition = "function", "f", []xo.Field{in}, "body"
			if s := f.procdef(p); s != test.exp {
				t.Errorf("expected %q, got %q", test.exp, s)
			}
		})
	}
}
