package cmd

import (
	"testing"

	"github.com/kenshaw/glob"
)

// TestSingularize checks the singular that names a type for a table, and the
// singular in the name of a unique index func.
func TestSingularize(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ s, exp string }{
		{"authors", "author"},
		{"books", "book"},
		{"book_authors", "book_author"},
		{"a_bit_of_everything", "a_bit_of_everything"},
		{"categories", "category"},
		{"addresses", "address"},
		{"people", "person"},
		{"children", "child"},
		{"order_details", "order_detail"},
		{"status", "status"},
		{"data", "data"},
		{"metadata", "metadata"},
		{"user_ids", "user_id"},
	} {
		if s := singularize(test.s); s != test.exp {
			t.Errorf("singularize(%q) = %q, want %q", test.s, s, test.exp)
		}
	}
}

// TestValidType checks that --include and --exclude match a table or a
// table and a field, and that --exclude wins.
func TestValidType(t *testing.T) {
	t.Parallel()
	g := func(s ...string) []*glob.Glob {
		var v []*glob.Glob
		for _, p := range s {
			z := new(glob.Glob)
			if err := z.UnmarshalText([]byte(p)); err != nil {
				t.Fatal(err)
			}
			v = append(v, z)
		}
		return v
	}
	for i, test := range []struct {
		include, exclude []string
		names            []string
		exp              bool
	}{
		{nil, nil, []string{"users"}, true},
		{nil, []string{"*.created_at"}, []string{"users", "created_at"}, false},
		{nil, []string{"*.created_at"}, []string{"users", "name"}, true},
		{nil, []string{"users.modified_at"}, []string{"books", "modified_at"}, true},
		{[]string{"book*"}, nil, []string{"books"}, true},
		{[]string{"book*"}, nil, []string{"authors"}, false},
		{[]string{"{books,authors}"}, nil, []string{"authors"}, true},
		{[]string{"book*"}, []string{"books"}, []string{"books"}, false},
	} {
		args := &Args{}
		args.SchemaParams.Include, args.SchemaParams.Exclude = g(test.include...), g(test.exclude...)
		if b := validType(args, false, test.names...); b != test.exp {
			t.Errorf("test %d: validType(%q) = %t, want %t", i, test.names, b, test.exp)
		}
	}
}

// TestOneLine checks that a view definition keeps its meaning on one line.
func TestOneLine(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ s, exp string }{
		{"", ""},
		{"SELECT a\nFROM t", "SELECT a FROM t"},
		{"SELECT a -- the key\nFROM t", "SELECT a /* the key */ FROM t"},
		{"SELECT a FROM t\n--ORDER BY a", "SELECT a FROM t /* ORDER BY a */"},
		{"SELECT a --\nFROM t", "SELECT a  FROM t"},
		{"SELECT a -- x */ y /* z\nFROM t", "SELECT a /* x  y  z */ FROM t"},
		{"SELECT 'it''s -- a'\nFROM t", "SELECT 'it''s -- a' FROM t"},
		{"SELECT \"a--b\", [c--d]\nFROM t", "SELECT \"a--b\", [c--d] FROM t"},
		{"SELECT a /* b -- c\n*/ FROM t", "SELECT a /* b -- c */ FROM t"},
	} {
		if s := oneLine(test.s); s != test.exp {
			t.Errorf("oneLine(%q) = %q, want %q", test.s, s, test.exp)
		}
	}
}
