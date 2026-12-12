package loader

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/xo/dbmeta"

	"github.com/xo/dbtpl/dialect"
	xo "github.com/xo/dbtpl/types"
)

// These functions write to the database, which dbmeta never does. Query mode
// learns the columns of a query by making a view of it, reading the columns of
// the view through dbmeta, and dropping the view. The statements that make and
// drop the view are the only SQL in dbtpl. See docs/decisions.

// connKey is the context key of a connection that the query mode holds.
const connKey xo.ContextKey = "conn"

// Execer runs a statement.
type Execer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

// WithConn returns a context whose statements run on conn. A temporary view
// exists only on the connection that made it, so query mode makes the view
// and reads it on one connection.
func WithConn(ctx context.Context, conn *sql.Conn) context.Context {
	return context.WithValue(ctx, connKey, conn)
}

// queryer returns the connection of the context, or its database.
func queryer(ctx context.Context) (dbmeta.Queryer, Execer) {
	var q dbmeta.Queryer
	var e Execer
	if conn, ok := ctx.Value(connKey).(*sql.Conn); ok {
		q, e = conn, conn
	} else {
		db, _ := ctx.Value(xo.DbKey).(*sql.DB)
		q, e = db, db
	}
	if logf, ok := ctx.Value(logKey).(func(string, ...any)); ok && logf != nil {
		l := logged{q: q, e: e, logf: logf}
		return l, l
	}
	return q, e
}

// ViewCreate makes a view of the query, named id, to read the columns of the
// query from. Oracle makes a global temporary table instead, as it always has.
func ViewCreate(ctx context.Context, id string, query []string) (sql.Result, error) {
	p := Profile(ctx)
	if !p.View {
		return nil, fmt.Errorf("making a view of the query: %s cannot make one", p.Dialect)
	}
	_, exec := queryer(ctx)
	q := strings.Join(query, "\n")
	var stmt string
	switch {
	case p.Family == dialect.Oracle:
		stmt = "CREATE GLOBAL TEMPORARY TABLE " + id + " ON COMMIT PRESERVE ROWS AS " + q
	case p.TempView != "":
		stmt = "CREATE " + p.TempView + " VIEW " + id + " AS " + q
	default:
		stmt = "CREATE VIEW " + viewName(ctx, id) + " AS " + q
	}
	return exec.ExecContext(ctx, stmt)
}

// viewSchema returns the schema that a view that is not temporary is made in,
// or the empty string for the schema of the user. Where the profile qualifies
// names, the view is made in the schema that dbtpl reads. On SAP HANA the
// schema of the user can be SYSTEM, which dbmeta does not read.
func viewSchema(ctx context.Context) string {
	p := Profile(ctx)
	if !p.Qualify || p.TempView != "" || p.Family == dialect.Oracle {
		return ""
	}
	_, _, schema, _ := get(ctx)
	return schema
}

// viewName returns the name of the view id, with its schema.
func viewName(ctx context.Context, id string) string {
	if s := viewSchema(ctx); s != "" {
		return s + "." + id
	}
	return id
}

// ViewSchema returns the schema that holds the view named id. A temporary view
// is in a schema of its own on PostgreSQL, which dbmeta names.
func ViewSchema(ctx context.Context, id string) (string, error) {
	if s := viewSchema(ctx); s != "" {
		return s, nil
	}
	if Profile(ctx).TempView == "" {
		return "", nil
	}
	_, m, _, err := get(ctx)
	if err != nil {
		return "", err
	}
	q, _ := queryer(ctx)
	for t, err := range dbmeta.Tables.Each(ctx, m, q, dbmeta.Args{Name: id, WithSystem: true}) {
		if err != nil {
			return "", fmt.Errorf("finding the schema of view %s: %w", id, err)
		}
		if t.Name == id {
			return t.Schema, nil
		}
	}
	return "", nil
}

// ViewTruncate empties the table that Oracle made for the query.
func ViewTruncate(ctx context.Context, id string) (sql.Result, error) {
	if Profile(ctx).Family != dialect.Oracle {
		return nil, nil
	}
	_, exec := queryer(ctx)
	return exec.ExecContext(ctx, "TRUNCATE TABLE "+id)
}

// ViewDrop drops the view named id.
func ViewDrop(ctx context.Context, id string) (sql.Result, error) {
	_, exec := queryer(ctx)
	if Profile(ctx).Family == dialect.Oracle {
		return exec.ExecContext(ctx, "DROP TABLE "+id)
	}
	return exec.ExecContext(ctx, "DROP VIEW "+viewName(ctx, id))
}

// ViewStrip removes from a query what a view of it cannot hold, and returns the
// query, the query for the view and a comment for each line.
func ViewStrip(ctx context.Context, query, inspect []string) ([]string, []string, []string, error) {
	switch Profile(ctx).Family {
	case dialect.Postgres:
		return PostgresViewStrip(query, inspect)
	case dialect.SQLServer:
		return SqlserverViewStrip(query, inspect)
	}
	return query, inspect, make([]string, len(query)), nil
}

// DescribeQuery returns the columns of a query from what the driver says of a
// result that has no rows. It is the way to read a query on a database that
// cannot make a view. A driver often cannot say whether a column is nullable,
// and a column it says nothing about is nullable.
//
// A SQLite driver gives no type for a column that is an expression, even a
// CAST. SQLite gives one to the column of a table made from the query, so a
// column with no type takes the type of that column (sqliteTypes).
func DescribeQuery(ctx context.Context, query []string) ([]*Column, error) {
	v, err := describe(ctx, query)
	if err != nil || Profile(ctx).Family != dialect.SQLite3 ||
		!slices.ContainsFunc(v, func(c *Column) bool { return c.DataType == "" }) {
		return v, err
	}
	types, err := sqliteTypes(ctx, query)
	if err != nil {
		return nil, err
	}
	for i, c := range v {
		if c.DataType == "" && i < len(types) {
			c.DataType = types[i]
		}
		if c.DataType == "" {
			c.DataType = sqliteFuncType(c.ColumnName, query)
		}
	}
	return v, nil
}

// sqliteFuncs are the SQLite functions whose result has one type whatever
// their arguments, by the type that the SQLite mapping reads. A function such
// as sum or max has the type of its argument, so it is not here.
var sqliteFuncs = map[string]string{
	"count":             "integer",
	"length":            "integer",
	"octet_length":      "integer",
	"instr":             "integer",
	"unicode":           "integer",
	"changes":           "integer",
	"total_changes":     "integer",
	"last_insert_rowid": "integer",
	"random":            "integer",
	"avg":               "real",
	"total":             "real",
}

// sqliteFuncType returns the type of a column of a query that is a call of a
// function in sqliteFuncs, or the empty string. SQLite gives such a column no
// type, even in a table made from the query. A column with no AS is named by
// its expression, as count(*), and a column with AS is found in the query.
// The outer call decides the type, as length in length(max(title)).
func sqliteFuncType(name string, query []string) string {
	if fn, _, ok := strings.Cut(name, "("); ok {
		return sqliteFuncs[strings.ToLower(strings.TrimSpace(fn))]
	}
	for _, c := range sqliteCalls(strings.Join(query, "\n")) {
		if strings.EqualFold(c.alias, name) {
			return sqliteFuncs[strings.ToLower(c.fn)]
		}
	}
	return ""
}

// sqliteCall is a call of a function in a query, and the name after it.
type sqliteCall struct {
	fn, alias string
}

// sqliteCalls returns each outer call of a function in a query that has a
// name after it, with or without AS, as count(*) AS n or avg(x) mean. A call
// inside another call is not returned, because the outer call decides the
// type of the column.
func sqliteCalls(query string) []sqliteCall {
	var calls []sqliteCall
	for i := 0; i < len(query); {
		start := i
		for i < len(query) && isWordByte(query[i]) {
			i++
		}
		if i == start {
			i++
			continue
		}
		fn := query[start:i]
		j := i
		for j < len(query) && (query[j] == ' ' || query[j] == '\t' || query[j] == '\n') {
			j++
		}
		if j >= len(query) || query[j] != '(' {
			continue
		}
		// skip to the parenthesis that closes the call
		depth := 0
		for ; j < len(query); j++ {
			if query[j] == '(' {
				depth++
			} else if query[j] == ')' {
				depth--
				if depth == 0 {
					break
				}
			}
		}
		if j >= len(query) {
			break
		}
		i = j + 1
		// the name after the call, with or without AS
		rest := strings.Fields(query[i:])
		if len(rest) > 1 && strings.EqualFold(rest[0], "AS") {
			rest = rest[1:]
		}
		if len(rest) == 0 {
			continue
		}
		alias := strings.Trim(strings.TrimRight(rest[0], ","), `"`)
		if alias != "" && isWord(alias) {
			calls = append(calls, sqliteCall{fn: fn, alias: alias})
		}
	}
	return calls
}

// isWordByte reports whether b can be part of a name.
func isWordByte(b byte) bool {
	return b == '_' || '0' <= b && b <= '9' || 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z'
}

// isWord reports whether s is a name.
func isWord(s string) bool {
	for i := range len(s) {
		if !isWordByte(s[i]) {
			return false
		}
	}
	return true
}

// describe returns the columns of a query as the driver describes them.
func describe(ctx context.Context, query []string) ([]*Column, error) {
	q, _ := queryer(ctx)
	rows, err := q.QueryContext(ctx, "SELECT * FROM ("+strings.Join(query, "\n")+") dbtpl_describe WHERE 1 = 0")
	if err != nil {
		return nil, fmt.Errorf("describing the query: %w", err)
	}
	defer rows.Close()
	types, err := rows.ColumnTypes()
	if err != nil {
		return nil, fmt.Errorf("describing the query: %w", err)
	}
	v := make([]*Column, len(types))
	for i, t := range types {
		typ := strings.ToLower(t.DatabaseTypeName())
		if prec, scale, ok := t.DecimalSize(); ok && prec > 0 {
			typ = fmt.Sprintf("%s(%d,%d)", typ, prec, scale)
		}
		nullable, ok := t.Nullable()
		v[i] = &Column{
			FieldOrdinal: i + 1,
			ColumnName:   t.Name(),
			DataType:     typ,
			NotNull:      ok && !nullable,
		}
	}
	return v, rows.Err()
}

// sqliteTypes returns the type that SQLite gives each column of the query,
// in order. SQLite gives a column of a table made with CREATE TABLE AS the
// affinity of its expression: INT, REAL, TEXT, NUM, or none. The table is
// made in a transaction that is rolled back, so it never outlives the call. It
// needs the one connection of the query mode, which WithConn holds, because
// the transaction and the read must use the same connection. Without one, it
// returns no types.
func sqliteTypes(ctx context.Context, query []string) (_ []string, err error) {
	if _, ok := ctx.Value(connKey).(*sql.Conn); !ok {
		return nil, nil
	}
	_, exec := queryer(ctx)
	if _, err := exec.ExecContext(ctx, "BEGIN"); err != nil {
		return nil, fmt.Errorf("typing the query: %w", err)
	}
	defer func() {
		if _, e := exec.ExecContext(ctx, "ROLLBACK"); e != nil && err == nil {
			err = fmt.Errorf("typing the query: %w", e)
		}
	}()
	id := "dbtpl_describe_" + strconv.FormatInt(time.Now().UnixNano(), 36)
	stmt := "CREATE TABLE " + id + " AS SELECT * FROM (" + strings.Join(query, "\n") + ") WHERE 1 = 0"
	if _, err := exec.ExecContext(ctx, stmt); err != nil {
		return nil, fmt.Errorf("typing the query: %w", err)
	}
	cols, err := TableColumns(ctx, id)
	if err != nil {
		return nil, err
	}
	types := make([]string, len(cols))
	for i, c := range cols {
		types[i] = strings.ToLower(c.DataType)
		if types[i] == "num" {
			types[i] = "numeric"
		}
	}
	return types, nil
}

// PostgresViewStrip strips '::type AS name' in queries.
func PostgresViewStrip(query, inspect []string) ([]string, []string, []string, error) {
	comments := make([]string, len(query))
	for i, line := range query {
		if pos := stripRE.FindStringIndex(line); pos != nil {
			query[i] = line[:pos[0]] + line[pos[1]:]
			comments[i] = line[pos[0]:pos[1]]
		}
	}
	return query, inspect, comments, nil
}

// stripRE is the regexp to match the '::type AS name' portion in a query,
// which is a quirk/requirement of generating queries for postgres.
var stripRE = regexp.MustCompile(`(?i)::[a-z][a-z0-9_\.]+\s+AS\s+[a-z][a-z0-9_\.]+`)

// logKey is the context key of the func that logs each statement.
const logKey xo.ContextKey = "log"

// WithLogger returns a context whose statements, those of dbmeta included, are
// passed to logf before they run.
func WithLogger(ctx context.Context, logf func(string, ...any)) context.Context {
	return context.WithValue(ctx, logKey, logf)
}

// logged runs each statement through the logger of a context.
type logged struct {
	q    dbmeta.Queryer
	e    Execer
	logf func(string, ...any)
}

// QueryContext satisfies [dbmeta.Queryer].
func (l logged) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	l.logf(query, args...)
	return l.q.QueryContext(ctx, query, args...)
}

// ExecContext satisfies [Execer].
func (l logged) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	l.logf(query, args...)
	return l.e.ExecContext(ctx, query, args...)
}
