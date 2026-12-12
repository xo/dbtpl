package main_test

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	_ "modernc.org/sqlite" // the pure Go SQLite driver, for the test database
)

// generateSchema is the schema of the generation test. It has a key the
// database makes, a foreign key, a unique column and an index, which are the
// facts the Go templates read. It also has two indexes on one column, which
// give one func, and an index on an expression, which gives none. editions
// has a key of two columns, which is not the rowid, a nullable foreign key
// and columns whose names start with a digit. printings refers to editions
// with its key columns in another order than the key has.
const generateSchema = `
CREATE TABLE authors (
  author_id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL
);
CREATE INDEX authors_name_idx ON authors (name);
CREATE TABLE books (
  book_id INTEGER PRIMARY KEY AUTOINCREMENT,
  author_id INTEGER NOT NULL REFERENCES authors (author_id),
  isbn TEXT NOT NULL UNIQUE,
  title TEXT NOT NULL,
  year INTEGER NOT NULL DEFAULT 2000,
  available TIMESTAMP
);
CREATE INDEX books_author_id_idx ON books (author_id);
CREATE INDEX books_author_id_idx2 ON books (author_id);
CREATE INDEX books_lower_title_idx ON books (lower(title), year);
CREATE TABLE editions (
  book_id INTEGER NOT NULL REFERENCES books (book_id),
  number INTEGER NOT NULL,
  editor_id INTEGER REFERENCES authors (author_id),
  "1x" INTEGER,
  "2x" INTEGER,
  PRIMARY KEY (book_id, number)
);
CREATE TABLE printings (
  printing_id INTEGER PRIMARY KEY,
  number INTEGER NOT NULL,
  book_id INTEGER NOT NULL,
  FOREIGN KEY (number, book_id) REFERENCES editions (number, book_id)
);
`

// generateQuery is the query of the generation test, in the form query mode
// reads from its input.
const generateQuery = `SELECT a.name AS author, b.title AS title
FROM books b
  INNER JOIN authors a ON a.author_id = b.author_id
WHERE b.year > %%year int%%`

// generateCountQuery is a query of the generation test whose columns are
// expressions: one with no AS, which takes the name of its function, two
// with a CAST, which the driver gives no type, and two calls of a function
// with AS and no CAST, which SQLite gives no type at all.
const generateCountQuery = `SELECT count(*), CAST(count(*) AS INTEGER) AS n,
  CAST(sum(year) AS REAL) AS total, avg(year) AS mean, length(max(title)) longest
FROM books`

// generatePageQuery is a query of the generation test with parameters where
// NULL is not a value, which the query is described with 0 for.
const generatePageQuery = `SELECT book_id, title FROM books
ORDER BY title
LIMIT %%limit int%% OFFSET %%offset int%%`

// generateLinesQuery is a query of the generation test with a comment at the
// end of a line, which only a newline ends.
const generateLinesQuery = `SELECT count(*) AS n -- the books
FROM books
WHERE year > %%year int%%`

// TestGenerateSQLite builds dbtpl with only the pure Go SQLite driver,
// generates Go code for a schema and for a query, and checks that the code
// builds. It needs the go command and no database server.
func TestGenerateSQLite(t *testing.T) {
	if testing.Short() {
		t.Skip("builds dbtpl and the generated code")
	}
	dir := t.TempDir()
	dbfile := filepath.Join(dir, "test.db")
	db, err := sql.Open("sqlite", dbfile)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(context.Background(), generateSchema); err != nil {
		t.Fatalf("applying the schema: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "dbtpl")
	run(t, ".", nil, "go", "build", "-tags", "no_drivers moderncsqlite", "-o", bin, ".")
	out := filepath.Join(dir, "models")
	if err := os.Mkdir(out, 0o755); err != nil {
		t.Fatal(err)
	}
	url := "moderncsqlite:" + dbfile
	run(t, dir, nil, bin, "schema", url, "-o", out)
	run(t, dir, strings.NewReader(generateQuery), bin, "query", url, "-o", out,
		"-M", "-B", "-2", "-T", "AuthorTitle", "-F", "AuthorTitlesByYear")
	run(t, dir, strings.NewReader(generateCountQuery), bin, "query", url, "-o", out,
		"-M", "-2", "-1", "-T", "BookCount")
	run(t, dir, strings.NewReader(generatePageQuery), bin, "query", url, "-o", out,
		"-M", "-2", "-T", "BookPage")
	run(t, dir, strings.NewReader(generateLinesQuery), bin, "query", url, "-o", out,
		"-2", "-1", "-T", "BookLines")
	run(t, dir, strings.NewReader(generateLinesQuery), bin, "query", url, "-o", out,
		"-M", "-2", "-1", "-T", "BookLinesTrimmed")
	// without -M the lines keep their newlines, and with it a comment still
	// ends at one
	for name, want := range map[string]string{
		"booklines.dbtpl.go":        "`SELECT count(*) AS n -- the books` + \"\\n\" +\n\t\t`FROM books` + \"\\n\" +",
		"booklinestrimmed.dbtpl.go": "`SELECT count(*) AS n -- the books ` + \"\\n\" +\n\t\t`FROM books ` +\n",
	} {
		if got := read(t, filepath.Join(out, name)); !strings.Contains(got, want) {
			t.Errorf("%s has no %q:\n%s", name, want, got)
		}
	}
	for _, name := range []string{"author.dbtpl.go", "book.dbtpl.go", "authortitle.dbtpl.go", "bookcount.dbtpl.go", "bookpage.dbtpl.go"} {
		if _, err := os.Stat(filepath.Join(out, name)); err != nil {
			t.Errorf("dbtpl wrote no %s", name)
		}
	}
	book := read(t, filepath.Join(out, "book.dbtpl.go"))
	for _, want := range []string{
		"func BookByIsbn(",
		"func BookByBookID(",
		"func BooksByAuthorID(",
		"func (b *Book) Author(",
		"ON CONFLICT (book_id) DO",
		"LastInsertId()",
	} {
		if !strings.Contains(book, want) {
			t.Errorf("book.dbtpl.go has no %q", want)
		}
	}
	if strings.Contains(book, "func BooksByYear(") {
		t.Error("book.dbtpl.go has a func for the index on an expression and a column")
	}
	// SQLite gives no type for a column that is an expression, so dbtpl reads
	// the type of the same column in a table made from the query, and for a
	// call of a function that SQLite gives no type there either, the type of
	// the function
	count := read(t, filepath.Join(out, "bookcount.dbtpl.go"))
	for _, want := range []string{`Count\s+int\s`, `N\s+int\s`, `Total\s+float64\s`, `Mean\s+float64\s`, `Longest\s+int\s`} {
		if !regexp.MustCompile(`(?m)^\s` + want).MatchString(count) {
			t.Errorf("bookcount.dbtpl.go has no field that matches %q:\n%s", want, count)
		}
	}
	edition := read(t, filepath.Join(out, "edition.dbtpl.go"))
	for _, want := range []string{
		"X1 ", "X2 ", // 1x and 2x, which were both X before
		`"1x", "2x"`,                                     // quoted in the SQL
		"if !e.EditorID.Valid {",                         // a null key refers to no row
		"book_id, number, editor_id",                     // the insert writes the key
		"func EditionByBookIDNumber(ctx context.Context", // the func printings calls
	} {
		if !strings.Contains(edition, want) {
			t.Errorf("edition.dbtpl.go has no %q", want)
		}
	}
	if printing := read(t, filepath.Join(out, "printing.dbtpl.go")); !strings.Contains(printing, "EditionByBookIDNumber(ctx, db, p.BookID, p.Number)") {
		t.Errorf("printing.dbtpl.go does not call the func of the key of editions in its order:\n%s", printing)
	}
	for _, test := range []struct {
		query, want string
		args        []string
	}{
		{"SELECT title FROM books", "--type (-T) is required", nil},
		{"SELECT 1 FROM books", "name it with AS", []string{"-T", "One"}},
		{"SELECT -year FROM books", "name it with AS", []string{"-T", "Minus"}},
	} {
		got := fail(t, dir, strings.NewReader(test.query), bin, append([]string{"query", url, "-o", out}, test.args...)...)
		if !strings.Contains(got, test.want) {
			t.Errorf("%s: the error is %q, want one that has %q", test.query, got, test.want)
		}
	}
	if _, err := os.Stat(filepath.Join(out, ".dbtpl.go")); err == nil {
		t.Error("dbtpl wrote .dbtpl.go for a query with no type")
	}
	if err := os.WriteFile(filepath.Join(out, "go.mod"), []byte("module models\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run(t, out, nil, "go", "vet", ".")
	// an import with an alias keeps the alias, which the templates read
	// through yaegi
	aliased := filepath.Join(dir, "aliased")
	if err := os.Mkdir(aliased, 0o755); err != nil {
		t.Fatal(err)
	}
	run(t, dir, nil, bin, "schema", url, "-o", aliased,
		"--go-import", "strs strings", "--go-inject", "var _ = strs.ToUpper",
		"--go-tag", "one", "--go-tag", "two")
	got := read(t, filepath.Join(aliased, "author.dbtpl.go"))
	if !strings.Contains(got, `strs "strings"`) {
		t.Errorf("author.dbtpl.go does not import strings as strs:\n%s", got)
	}
	// each build tag must be set, so the tags join with &&
	if !strings.HasPrefix(got, "//go:build one && two\n") {
		t.Errorf("author.dbtpl.go does not start with the build tags:\n%s", got)
	}
	// the dot template writes its default statements, so that a node is the
	// table it holds and not an ellipse around it
	dot := filepath.Join(dir, "dot")
	if err := os.Mkdir(dot, 0o755); err != nil {
		t.Fatal(err)
	}
	run(t, dir, nil, bin, "schema", url, "-o", dot, "-t", "dot")
	if got := read(t, filepath.Join(dot, "dbtpl.dbtpl.dot")); !strings.Contains(got, "node [shape=none, margin=0]") {
		t.Errorf("dbtpl.dbtpl.dot has no default node shape:\n%s", got)
	}
	// the mermaid template writes an ER diagram that zuzu reads: an alias
	// for each table, each type and name as one word, and the cardinality
	// of each foreign key from its columns
	mermaid := filepath.Join(dir, "mermaid")
	if err := os.Mkdir(mermaid, 0o755); err != nil {
		t.Fatal(err)
	}
	run(t, dir, nil, bin, "schema", url, "-o", mermaid, "-t", "mermaid")
	got = read(t, filepath.Join(mermaid, "dbtpl.dbtpl.mmd"))
	for _, want := range []string{
		"---\ntitle: \"main\"\nconfig:\n  zuzu.pack: true\n---\nerDiagram\n",
		"  direction LR\n",
		"  books[\"books\"] {\n",
		"    integer book_id PK\n",
		"    text isbn UK\n",
		"    integer _1x \"1x\"\n",
		// not null, and not part of the primary key
		"  authors ||..o{ books : \"author_id\"\n",
		// part of the primary key
		"  books ||--o{ editions : \"book_id\"\n",
		// nullable
		"  authors |o..o{ editions : \"editor_id\"\n",
		// more than one column, in the order of the key of editions
		"  editions ||..o{ printings : \"(book_id, number)\"\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("dbtpl.dbtpl.mmd has no %q:\n%s", want, got)
		}
	}
	// a bool flag that is true by default is turned off by its negated form
	run(t, dir, nil, bin, "schema", url, "-o", mermaid, "-t", "mermaid", "--no-mermaid-pack")
	if got := read(t, filepath.Join(mermaid, "dbtpl.dbtpl.mmd")); strings.Contains(got, "zuzu.pack") {
		t.Errorf("dbtpl.dbtpl.mmd has zuzu.pack with --no-mermaid-pack:\n%s", got)
	}
}

// fail runs a command in a folder that must fail, and returns its output.
func fail(t *testing.T, dir string, stdin *strings.Reader, name string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), name, args...)
	cmd.Dir = dir
	cmd.Stdin = stdin
	buf, err := cmd.CombinedOutput()
	if err == nil {
		t.Errorf("%s %s did not fail:\n%s", name, strings.Join(args, " "), buf)
	}
	return string(buf)
}

// run runs a command in a folder and fails the test with its output when it
// fails.
func run(t *testing.T, dir string, stdin *strings.Reader, name string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), name, args...)
	cmd.Dir = dir
	if stdin != nil {
		cmd.Stdin = stdin
	}
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	if err := cmd.Run(); err != nil {
		t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, buf.String())
	}
}
