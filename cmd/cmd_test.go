package cmd

import "testing"

// TestParseArg checks that the peek at --template and --src reads each form
// of a flag.
func TestParseArg(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		args []string
		exp  string
	}{
		{[]string{"dbtpl", "schema", "--template", "dot"}, "dot"},
		{[]string{"dbtpl", "schema", "--template=dot"}, "dot"},
		{[]string{"dbtpl", "schema", "-t", "dot"}, "dot"},
		{[]string{"dbtpl", "schema", "-t=dot"}, "dot"},
		{[]string{"dbtpl", "schema", "-tdot"}, "dot"},
		{[]string{"dbtpl", "schema", "--template-other=x"}, ""},
		{[]string{"dbtpl", "schema", "-T", "Type"}, ""},
		{[]string{"dbtpl", "schema", "--template"}, ""},
		{[]string{"dbtpl", "schema"}, ""},
	} {
		if s := parseArg("--template", "-t", test.args); s != test.exp {
			t.Errorf("%q: expected %q, got %q", test.args, test.exp, s)
		}
	}
}
