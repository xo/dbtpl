//go:build ignore

// Command gen writes the paragraph of README.md that names the databases
// that dbtpl reaches. It reads the driver list of internal/drivers, the
// schemes of dburl and the tier of each profile in dialect/dialect.go, so the
// paragraph does not drift from them.
//
// Run it in the root of the repository before a commit:
//
//	go run gen.go
//
// With -check, it changes nothing, and fails when README.md is not what it
// would write. TestReadmeIsGenerated runs it so.
package main

import (
	"bytes"
	"cmp"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/xo/dbmeta"
	"github.com/xo/dburl"

	"github.com/xo/dbtpl/dialect"
	"github.com/xo/dbtpl/internal/drivers"
)

// The markers of the paragraph in README.md.
const (
	begin = "<!-- DATABASES BEGIN -->\n"
	end   = "<!-- DATABASES END -->"
)

func main() {
	check := flag.Bool("check", false, "fail when README.md is out of date, and change nothing")
	flag.Parse()
	if err := run("README.md", *check); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

// run writes the paragraph between the markers of the file at path, or, with
// check, reports whether the file holds it.
func run(path string, check bool) error {
	para, err := paragraph()
	if err != nil {
		return err
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	i, j := bytes.Index(body, []byte(begin)), bytes.Index(body, []byte(end))
	if i == -1 || j < i {
		return fmt.Errorf("%s has no %q and %q markers", path, strings.TrimSpace(begin), end)
	}
	out := slices.Concat(body[:i+len(begin)], []byte(para), body[j:])
	switch {
	case !check:
		return os.WriteFile(path, out, 0o644)
	case !bytes.Equal(out, body):
		return fmt.Errorf("%s is out of date: run go run gen.go", path)
	}
	return nil
}

// paragraph returns the paragraph: the databases of the tested tier, then
// every other database, each with a link to its Go driver.
func paragraph() (string, error) {
	dialects := make(map[string]string)
	for _, s := range dburl.BaseSchemes() {
		dialects[s.Name] = s.Dialect
	}
	all := drivers.All()
	slices.SortFunc(all, func(a, b drivers.Driver) int {
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	var tested, others []string
	for _, d := range all {
		name, ok := dialects[d.Tag]
		if !ok {
			return "", fmt.Errorf("dburl has no scheme %q", d.Tag)
		}
		if dialect.For(dbmeta.Dialect(name)).Tier == dialect.Tested {
			tested = append(tested, d.Name)
			continue
		}
		s := fmt.Sprintf("[%s](https://pkg.go.dev/%s)", d.Name, d.Pkg)
		if d.OptIn {
			s += fmt.Sprintf(" (build with `-tags %s`)", d.Tag)
		}
		others = append(others, s)
	}
	if len(tested) == 0 || len(others) == 0 {
		return "", fmt.Errorf("found %d tested and %d other databases", len(tested), len(others))
	}
	return fmt.Sprintf(
		"The generated code was built and run against %s.\n\n"+
			"`dbtpl` also reads the following databases, and writes code for them. "+
			"The functionality and the generated code are limited for them, and they "+
			"are not in the tested tier. Each name links to its Go driver: %s.\n",
		join(tested), join(others),
	), nil
}

// join joins the items as a list in a sentence.
func join(items []string) string {
	if len(items) == 1 {
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}
