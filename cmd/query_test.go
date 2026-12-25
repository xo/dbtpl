package cmd

import (
	"fmt"
	"testing"
)

// TestFieldName checks which column names of a query give a field, and that
// any other name is an error that names the column.
func TestFieldName(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		exp  string
	}{
		{"title", "title"},
		{"Title2", "Title2"},
		{"a_", "a_"},
		{"_a", "_a"},
		{"_1a", "_1a"},
		{"count(*)", "count"},
		{"max (year)", "max"},
	} {
		s, err := fieldName(1, test.name)
		if err != nil {
			t.Errorf("%q: expected no error, got: %v", test.name, err)
		}
		if s != test.exp {
			t.Errorf("%q: expected %q, got %q", test.name, test.exp, s)
		}
	}
	for _, name := range []string{"", "_", "__", "_1", "__9_", "1", "1x", "1+1", "a + b", "count(*):1"} {
		exp := fmt.Sprintf("column 2 of the query, %q, has no name that a Go field can take: name it with AS", name)
		switch s, err := fieldName(2, name); {
		case err == nil:
			t.Errorf("%q: expected an error, got %q", name, s)
		case err.Error() != exp:
			t.Errorf("%q: expected %q, got %q", name, exp, err)
		}
	}
}
