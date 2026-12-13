package types

import (
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
)

func TestDefinitionIsLiteralBlock(t *testing.T) {
	tests := []struct {
		def    string
		header string
		exp    string
	}{
		{"select 1", "|-", "select 1"},
		{"select 1\n", "|-", "select 1"},
		{"select a: b # c\n  from x\n", "|-", "select a: b # c\n  from x"},
		{"begin\n  x := 1;  \n\n  \nend\n\n", "|-", "begin\n  x := 1;\n\n\nend"},
		{" SELECT a\n   FROM t;", "|2-", " SELECT a\n   FROM t;"},
	}
	for _, test := range tests {
		t.Run(test.def, func(t *testing.T) {
			set := Set{Schemas: []Schema{{
				Procs:  []Proc{{Name: "p", Definition: test.def}},
				Tables: []Table{{Name: "t", Definition: test.def}},
			}}}
			buf, err := yaml.Marshal(set)
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}
			if n := strings.Count(string(buf), "definition: "+test.header+"\n"); n != 2 {
				t.Errorf("expected 2 definitions with header %s, got %d:\n%s", test.header, n, buf)
			}
			for line := range strings.SplitSeq(string(buf), "\n") {
				if strings.TrimRight(line, " \t") != line {
					t.Errorf("expected no trailing white space, got %q", line)
				}
			}
			var v struct {
				Schemas []struct {
					Procs  []struct{ Definition string }
					Tables []struct{ Definition string }
				}
			}
			if err := yaml.Unmarshal(buf, &v); err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}
			if s := v.Schemas[0].Procs[0].Definition; s != test.exp {
				t.Errorf("expected proc definition %q, got %q", test.exp, s)
			}
			if s := v.Schemas[0].Tables[0].Definition; s != test.exp {
				t.Errorf("expected table definition %q, got %q", test.exp, s)
			}
		})
	}
}
