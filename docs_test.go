package main_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/xo/dbmeta"
	"github.com/xo/dburl"

	"github.com/xo/dbtpl/dialect"
	"github.com/xo/dbtpl/internal/drivers"
)

// These tests read the repository and not the package. They hold the
// documents together: every link, every decision named by number, every test
// a document names, and the table of databases.

// markdownLink matches a relative link, and leaves an absolute one alone.
var markdownLink = regexp.MustCompile(`\]\((?:\./)?([^)#:]+\.md)(#[^)]*)?\)`)

// decisionRef matches a bare reference to a decision, such as D003.
var decisionRef = regexp.MustCompile(`\bD([0-9]{3})\b`)

// foreignRef matches a decision of another project, such as dbmeta D110.
// Those projects number their own decisions.
var foreignRef = regexp.MustCompile(`\b(?:dbmeta|dbimp|dburl|usql)(?:'s)?\s+D[1-9][0-9]*` +
	`(?:(?:,\s*|\s+and\s+|\s+to\s+|\s+or\s+)D[1-9][0-9]*)*`)

// bareMention matches a document named in running text, which is how a Go
// comment points at one.
var bareMention = regexp.MustCompile(`(?:^|[\s` + "`" + `(])((?:docs/)[A-Z][A-Z_]*\.md)`)

// TestEveryMarkdownLinkResolves checks that each file a document links to, and
// each document a Go comment names, exists.
func TestEveryMarkdownLinkResolves(t *testing.T) {
	t.Parallel()
	for _, path := range repoFiles(t, ".md", ".go") {
		body := read(t, path)
		dir := filepath.Dir(path)
		for _, m := range markdownLink.FindAllStringSubmatch(body, -1) {
			target := filepath.Join(dir, m[1])
			if _, err := os.Stat(target); err != nil {
				t.Errorf("%s: link to %s does not resolve to %s", path, m[1], target)
			}
		}
		if strings.HasSuffix(path, ".md") {
			continue
		}
		for _, m := range bareMention.FindAllStringSubmatch(body, -1) {
			if _, err := os.Stat(m[1]); err != nil {
				t.Errorf("%s: names %s, which is not a file. Moving a document "+
					"means fixing the comments that point at it", path, m[1])
			}
		}
	}
}

// TestEveryDecisionReferenceExists checks that a decision named by number is
// a decision that was written.
func TestEveryDecisionReferenceExists(t *testing.T) {
	t.Parallel()
	written := make(map[string]bool)
	for _, d := range decisions(t) {
		written[d.num] = true
	}
	for _, path := range repoFiles(t, ".md", ".go") {
		body := foreignRef.ReplaceAllString(read(t, path), "")
		for _, m := range decisionRef.FindAllStringSubmatch(body, -1) {
			if !written[m[1]] {
				t.Errorf("%s: refers to D%s, which is not in docs/decisions", path, m[1])
			}
		}
	}
}

// TestEveryTestNameInTheDocsExists checks that a test a document names is a
// test that is written. A rule is paired with the test that holds it, and a
// renamed test leaves the rule pointing at nothing.
func TestEveryTestNameInTheDocsExists(t *testing.T) {
	t.Parallel()
	written := make(map[string]bool)
	for _, path := range repoFiles(t, "_test.go") {
		for _, m := range regexp.MustCompile(`(?m)^func (Test[A-Za-z0-9]+)\(`).
			FindAllStringSubmatch(read(t, path), -1) {
			written[m[1]] = true
		}
	}
	var named int
	for _, path := range repoFiles(t, ".md") {
		for _, m := range regexp.MustCompile(`\bTest[A-Z][A-Za-z0-9]*`).FindAllString(read(t, path), -1) {
			named++
			if !written[m] {
				t.Errorf("%s: names %s, which no test defines", path, m)
			}
		}
	}
	if named == 0 {
		t.Error("no document names a test, so this guards nothing")
	}
}

// decision is one file in docs/decisions.
type decision struct {
	num    string
	title  string
	status string
	file   string
}

// decisionFile names a decision file: D, the number in three digits, and the
// title in lower case words joined by hyphens.
var decisionFile = regexp.MustCompile(`^D(\d{3})-[a-z0-9-]+\.md$`)

// decisions reads every decision in docs/decisions, in order. Each opens with
// its number, its title and its status:
//
//	# D001. dbtpl is set up for coding agents like every xo repository
//
//	Status: Decided.
func decisions(t *testing.T) []decision {
	t.Helper()
	dir := filepath.Join("docs", "decisions")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	head := regexp.MustCompile(`\A# D(\d{3})\. (.+)\n\nStatus: (.+)\.\n`)
	var out []decision
	for _, e := range entries {
		if e.Name() == "README.md" {
			continue
		}
		name := decisionFile.FindStringSubmatch(e.Name())
		if name == nil {
			t.Errorf("%s: a decision file is named D, three digits, a hyphen and the"+
				" title in lower case words, such as D001-agents.md", e.Name())
			continue
		}
		m := head.FindStringSubmatch(read(t, filepath.Join(dir, e.Name())))
		if m == nil {
			t.Errorf("%s: a decision opens with \"# D<nnn>. <title>\", a blank line and"+
				" \"Status: <status>.\"", e.Name())
			continue
		}
		if name[1] != m[1] {
			t.Errorf("%s holds D%s. The file name and the heading name one decision", e.Name(), m[1])
		}
		out = append(out, decision{num: m[1], title: m[2], status: m[3], file: e.Name()})
	}
	if len(out) == 0 {
		t.Fatalf("no decision in %s", dir)
	}
	return out
}

// TestTheDecisionIndexIsComplete checks the table in docs/decisions/README.md
// against the decision files.
func TestTheDecisionIndexIsComplete(t *testing.T) {
	t.Parallel()
	index := read(t, filepath.Join("docs", "decisions", "README.md"))
	rows := make(map[string]string)
	for _, m := range regexp.MustCompile(`(?m)^\| \[D(\d{3})\]\(.*$`).FindAllStringSubmatch(index, -1) {
		rows[m[1]] = m[0]
	}
	written := make(map[string]bool)
	for _, d := range decisions(t) {
		written[d.num] = true
		want := fmt.Sprintf("| [D%s](%s) | %s | %s |", d.num, d.file, d.title, d.status)
		switch got, ok := rows[d.num]; {
		case !ok:
			t.Errorf("D%s has no row in docs/decisions/README.md. Add:\n%s", d.num, want)
		case got != want:
			t.Errorf("D%s: the row in docs/decisions/README.md is\n%s\nand the file says\n%s", d.num, got, want)
		}
	}
	for num := range rows {
		if !written[num] {
			t.Errorf("docs/decisions/README.md has a row for D%s, and no file holds it", num)
		}
	}
}

// TestAnAmendmentPointsBothWays checks that two decisions that amend or
// supersede each other both say so in their status, so that a reader who
// finds the older one learns of the newer one.
func TestAnAmendmentPointsBothWays(t *testing.T) {
	t.Parallel()
	status := make(map[string]string)
	for _, d := range decisions(t) {
		status[d.num] = d.status
	}
	naming := regexp.MustCompile(`(?i)\b(?:amends|supersedes|superseded by|amended by) D(\d{3})`)
	for num, s := range status {
		for _, m := range naming.FindAllStringSubmatch(s, -1) {
			other, ok := status[m[1]]
			switch {
			case !ok:
				t.Errorf("D%s names D%s, which is not a decision", num, m[1])
			case !strings.Contains(other, "D"+num):
				t.Errorf("D%s says %q, and the status of D%s does not name D%s", num, s, m[1], num)
			}
		}
	}
}

// TestTheRootHoldsFourDocuments holds D001. A document in the root that is not
// one of the four is one that nobody filed.
func TestTheRootHoldsFourDocuments(t *testing.T) {
	t.Parallel()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	allowed := []string{"AGENTS.md", "CLAUDE.md", "CONTRIBUTING.md", "README.md"}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") && !slices.Contains(allowed, e.Name()) {
			t.Errorf("%s is in the repository root. Only %s belong there, and the rest goes in docs/. See D001",
				e.Name(), strings.Join(allowed, ", "))
		}
	}
	for _, name := range allowed {
		if _, err := os.Stat(name); err != nil {
			t.Errorf("%s is missing from the repository root", name)
		}
	}
}

// TestClaudeImportsAgents holds D001. AGENTS.md holds the rules and CLAUDE.md
// imports it. A link does not work, because a Windows checkout writes a link
// as a small text file.
func TestClaudeImportsAgents(t *testing.T) {
	t.Parallel()
	info, err := os.Lstat("CLAUDE.md")
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		t.Fatal("CLAUDE.md is a symbolic link. Make it a file that holds @AGENTS.md. See D001")
	}
	if got := strings.TrimSpace(read(t, "CLAUDE.md")); got != "@AGENTS.md" {
		t.Errorf("CLAUDE.md holds %q. It holds only @AGENTS.md, and the rules go in AGENTS.md. See D001", got)
	}
}

// TestEveryDocumentIsInBothTables checks that each document in docs/ is named
// in AGENTS.md and in README.md. AGENTS.md says a document that is not in its
// table does not exist, and this test holds that true.
func TestEveryDocumentIsInBothTables(t *testing.T) {
	t.Parallel()
	entries, err := os.ReadDir("docs")
	if err != nil {
		t.Fatal(err)
	}
	var found int
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		found++
		for _, name := range []string{"AGENTS.md", "README.md"} {
			if !strings.Contains(read(t, name), "docs/"+e.Name()) {
				t.Errorf("%s does not name docs/%s", name, e.Name())
			}
		}
	}
	if found == 0 {
		t.Error("docs/ holds no document, so this guards nothing")
	}
}

// TestTheDatabaseTableIsCurrent holds D004. The table in docs/DATABASES.md has
// one row for each driver that dbtpl can link, with the dialect that dburl
// gives the scheme and the tier of its profile. Run go generate in
// internal/drivers to write it again.
func TestTheDatabaseTableIsCurrent(t *testing.T) {
	t.Parallel()
	doc := read(t, filepath.Join("docs", "DATABASES.md"))
	schemes := make(map[string]string)
	for _, s := range dburl.BaseSchemes() {
		schemes[s.Name] = s.Dialect
	}
	all := drivers.All()
	rows := regexp.MustCompile("(?m)^\\| [^|]+ \\| `[a-z0-9]+` \\|").FindAllString(doc, -1)
	if len(rows) != len(all) {
		t.Errorf("docs/DATABASES.md has %d rows and dbtpl links %d drivers. Run go generate ./internal/drivers",
			len(rows), len(all))
	}
	for _, d := range all {
		name, ok := schemes[d.Tag]
		if !ok {
			t.Errorf("the driver %s has no dburl scheme of that name", d.Tag)
			continue
		}
		p := dialect.For(dbmeta.Dialect(name))
		want := fmt.Sprintf("| %s | `%s` | `%s` | %s |", d.Name, d.Tag, name, p.Tier)
		if !strings.Contains(doc, want) {
			t.Errorf("docs/DATABASES.md has no row that starts %s. Run go generate ./internal/drivers", want)
		}
	}
}

// TestTheReadmeCountsTheDrivers checks the number of drivers that README.md
// and the documents give.
func TestTheReadmeCountsTheDrivers(t *testing.T) {
	t.Parallel()
	n := strconv.Itoa(len(drivers.All()))
	for _, path := range []string{"README.md", filepath.Join("docs", "PLAN.md"),
		filepath.Join("docs", "decisions", "D004-dbtpl-links-the-drivers-that-usql-links.md")} {
		for _, m := range regexp.MustCompile(`\b([0-9]+) drivers\b`).FindAllStringSubmatch(read(t, path), -1) {
			if m[1] != n {
				t.Errorf("%s says %s drivers, and dbtpl links %s", path, m[1], n)
			}
		}
	}
}

// repoFiles returns every file under the root whose name ends in one of the
// suffixes. It skips hidden folders, the examples and the build output.
func repoFiles(t *testing.T, suffixes ...string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir() && path != "." && (strings.HasPrefix(d.Name(), ".") || d.Name() == "_examples" || d.Name() == "build"):
			return filepath.SkipDir
		case d.IsDir():
			return nil
		}
		for _, s := range suffixes {
			if strings.HasSuffix(path, s) {
				out = append(out, path)
				break
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// read returns the content of a file.
func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
