// Package loader reads the schema of a database for the code generator.
//
// Every metadata statement comes from dbmeta. This package holds none of its
// own. It turns what dbmeta returns into the rows the generator reads, and it
// keeps the few rules that are about generating code rather than about the
// database, such as which column the database fills itself.
//
// Each function takes the context that [Open] returns, which carries the
// database, the dialect and the schema.
package loader

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/xo/dbmeta"

	"github.com/xo/dbtpl/dialect"
	xo "github.com/xo/dbtpl/types"
)

// Error is a loader error.
type Error string

// Error satisfies the error interface.
func (err Error) Error() string {
	return string(err)
}

// Error values.
const (
	// ErrNoModel is the error for a dialect that has no dbmeta model linked.
	ErrNoModel Error = "no dbmeta model is linked for the dialect"
	// ErrNotOpen is the error for a context that [Open] did not make.
	ErrNotOpen Error = "the loader was not opened"
)

// Context keys.
const (
	// metaKey is the context key of the dbmeta value.
	metaKey xo.ContextKey = "dbmeta"
	// quotingKey is the context key of the session state that decides how a
	// string literal is written.
	quotingKey xo.ContextKey = "quoting"
)

// Open reads the version of the database and returns a context that carries
// the database, the dialect, the dbmeta value and the schema. When schema is
// empty, the schema is the current schema of the session.
func Open(ctx context.Context, db *sql.DB, d dbmeta.Dialect, schema string) (context.Context, error) {
	if _, ok := d.Info(); !ok {
		return nil, fmt.Errorf("opening %s: %w", d, ErrNoModel)
	}
	m, err := dbmeta.Open(ctx, d, db)
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", d, err)
	}
	ctx = context.WithValue(ctx, xo.DriverKey, string(d))
	ctx = context.WithValue(ctx, xo.DbKey, db)
	ctx = context.WithValue(ctx, metaKey, m)
	// A product with no such state answers the zero value, and so does one
	// whose state cannot be read, which then writes a backslash as it is.
	quoting, _ := d.Quoting(ctx, db)
	ctx = context.WithValue(ctx, quotingKey, quoting)
	if schema == "" {
		if schema, err = Schema(ctx); err != nil {
			return nil, err
		}
	}
	return context.WithValue(ctx, xo.SchemaKey, schema), nil
}

// get returns the database, the dbmeta value and the schema of the context.
func get(ctx context.Context) (dbmeta.Queryer, *dbmeta.Meta, string, error) {
	m, ok := ctx.Value(metaKey).(*dbmeta.Meta)
	if !ok {
		return nil, nil, "", ErrNotOpen
	}
	q, _ := queryer(ctx)
	schema, _ := ctx.Value(xo.SchemaKey).(string)
	return q, m, schema, nil
}

// Profile returns the dialect profile of the context.
func Profile(ctx context.Context) dialect.Profile {
	d, _ := ctx.Value(xo.DriverKey).(string)
	return dialect.For(dbmeta.Dialect(d))
}

// NthParam returns a func that writes the bind parameter at position i,
// counting from 0.
func NthParam(ctx context.Context) (func(int) string, error) {
	if _, _, _, err := get(ctx); err != nil {
		return nil, err
	}
	p := Profile(ctx)
	return func(i int) string {
		return p.Placeholder(i + 1)
	}, nil
}

// supports reports whether the dialect of m answers q.
func supports[T any](m *dbmeta.Meta, q *dbmeta.Query[T]) bool {
	return q.Support(m) == dbmeta.Supported
}

// collect reads every row of q.
func collect[T any](ctx context.Context, q *dbmeta.Query[T], args dbmeta.Args) ([]T, error) {
	db, m, _, err := get(ctx)
	if err != nil {
		return nil, err
	}
	if !supports(m, q) {
		return nil, nil
	}
	var v []T
	for row, err := range q.Each(ctx, m, db, args) {
		switch {
		case errors.Is(err, dbmeta.ErrNotSupported):
			return nil, nil
		case err != nil:
			return nil, fmt.Errorf("reading %s: %w", q.Name(), err)
		}
		v = append(v, row)
	}
	return v, nil
}

// Schema returns the current schema of the session, or the empty string when
// the database has no current schema.
func Schema(ctx context.Context) (string, error) {
	db, m, _, err := get(ctx)
	if err != nil {
		return "", err
	}
	if !supports(m, dbmeta.CurrentSchema) {
		return "", nil
	}
	v, ok, err := dbmeta.First(dbmeta.CurrentSchema.Each(ctx, m, db, dbmeta.Args{}))
	switch {
	case errors.Is(err, dbmeta.ErrNotSupported), err == nil && !ok:
		return "", nil
	case err != nil:
		return "", fmt.Errorf("reading the current schema: %w", err)
	}
	return name(ctx, v.Name), nil
}

// paramName returns the name the generator uses for a parameter of a routine.
// SQL Server writes the at sign of a parameter as part of its name, and the
// generator writes the name without it, as it always has.
func paramName(ctx context.Context, s string) string {
	return name(ctx, strings.TrimPrefix(s, "@"))
}

// FoldsUpper reports whether the database keeps a name that was not quoted in
// upper case, as Oracle, Firebird and SAP HANA do. dbmeta says which ones do.
func FoldsUpper(ctx context.Context) bool {
	if Profile(ctx).Family == dialect.Oracle {
		return true
	}
	d, _ := ctx.Value(xo.DriverKey).(string)
	info, ok := dbmeta.Dialect(d).Info()
	return ok && info.Fold == dbmeta.FoldUpper
}

// name returns the name the generator uses for a name the database returned.
// A database that folds a name to upper case keeps a name that was not quoted
// in upper case, and the generator writes it in lower case, as it always has
// on Oracle.
func name(ctx context.Context, s string) string {
	if FoldsUpper(ctx) && s == strings.ToUpper(s) {
		return strings.ToLower(s)
	}
	return s
}

// DBName returns the name the database holds for a name the loader gave.
// Where the database folds a name to upper case, the loader gives the name in
// lower case, and DBName gives it in upper case again. A quoted name must be
// in this case to name the same object.
func DBName(ctx context.Context, s string) string {
	if s == "" {
		return ""
	}
	d, _ := ctx.Value(xo.DriverKey).(string)
	if FoldsUpper(ctx) && s == strings.ToLower(s) {
		return dbmeta.Dialect(d).FoldIdentifier(s)
	}
	return s
}

// plainRE matches a name that no product needs quoted for its characters.
var plainRE = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// NeedsQuote reports whether a name that the loader gave must be quoted in
// SQL to name the same object: a name that is not a plain word, such as 1x, a
// reserved word of the product, such as year on Firebird, or a name that the
// product folds to another case, such as MyTable on PostgreSQL. Where the
// database folds a name to upper case, as Oracle does, the loader gives an
// upper case name in lower case, so a name with an upper case letter in it
// was quoted when it was made. Quote the name that [DBName] gives.
func NeedsQuote(ctx context.Context, s string) bool {
	switch d, _ := ctx.Value(xo.DriverKey).(string); {
	case !plainRE.MatchString(s), dbmeta.Dialect(d).Reserved(s):
		return true
	case FoldsUpper(ctx):
		return s != strings.ToLower(s)
	default:
		return dbmeta.Dialect(d).FoldIdentifier(s) != s
	}
}

// args returns the filter of the schema of the context, and of the parent
// named.
func args(ctx context.Context, parent string) dbmeta.Args {
	_, _, schema, _ := get(ctx)
	return dbmeta.Args{Schema: DBName(ctx, schema), Parent: DBName(ctx, parent)}
}

// Enum is an enumerated type.
type Enum struct {
	EnumName string `json:"enum_name"`
}

// EnumValue is one label of an enumerated type.
type EnumValue struct {
	EnumValue  string `json:"enum_value"`
	ConstValue int    `json:"const_value"`
}

// Enums returns the enumerated types of the schema. A MySQL enum is a column
// rather than a type, and it is named for the column.
func Enums(ctx context.Context) ([]*Enum, error) {
	if Profile(ctx).Family == dialect.MySQL {
		cols, err := mysqlEnumColumns(ctx)
		if err != nil {
			return nil, err
		}
		var v []*Enum
		for _, c := range cols {
			if !slices.ContainsFunc(v, func(e *Enum) bool { return e.EnumName == c.Name }) {
				v = append(v, &Enum{EnumName: c.Name})
			}
		}
		return v, nil
	}
	rows, err := collect(ctx, dbmeta.EnumValues, args(ctx, ""))
	if err != nil {
		return nil, err
	}
	var v []*Enum
	for _, r := range rows {
		n := name(ctx, r.Enum)
		if !slices.ContainsFunc(v, func(e *Enum) bool { return e.EnumName == n }) {
			v = append(v, &Enum{EnumName: n})
		}
	}
	return v, nil
}

// EnumValues returns the labels of an enumerated type, in sort order.
func EnumValues(ctx context.Context, enum string) ([]*EnumValue, error) {
	if Profile(ctx).Family == dialect.MySQL {
		return MysqlEnumValues(ctx, enum)
	}
	a := args(ctx, "")
	a.Name = DBName(ctx, enum)
	rows, err := collect(ctx, dbmeta.EnumValues, a)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(rows, func(a, b dbmeta.EnumValue) int { return cmp.Compare(a.Ordinal, b.Ordinal) })
	var v []*EnumValue
	for i, r := range rows {
		if r.Enum != a.Name {
			continue
		}
		v = append(v, &EnumValue{EnumValue: r.Label, ConstValue: i + 1})
	}
	return v, nil
}

// mysqlEnumColumns returns the columns of the schema whose type is an enum.
func mysqlEnumColumns(ctx context.Context) ([]dbmeta.Column, error) {
	rows, err := collect(ctx, dbmeta.Columns, args(ctx, ""))
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(rows, func(c dbmeta.Column) bool {
		return !isMysqlEnum(c.DataType)
	}), nil
}

// isMysqlEnum reports whether a MySQL column type is an enum.
func isMysqlEnum(typ string) bool {
	return strings.HasPrefix(strings.ToLower(typ), "enum(")
}

// enumsByLabels returns the names of the enums of the schema, by the key that
// enumKey gives their labels.
func enumsByLabels(ctx context.Context) (map[string]string, error) {
	rows, err := collect(ctx, dbmeta.EnumValues, args(ctx, ""))
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(rows, func(a, b dbmeta.EnumValue) int { return cmp.Compare(a.Ordinal, b.Ordinal) })
	labels := make(map[string][]string)
	var names []string
	for _, r := range rows {
		if _, ok := labels[r.Enum]; !ok {
			names = append(names, r.Enum)
		}
		labels[r.Enum] = append(labels[r.Enum], r.Label)
	}
	m := make(map[string]string, len(names))
	for _, n := range names {
		k := strings.Join(labels[n], "\x00")
		if _, ok := m[k]; !ok {
			m[k] = name(ctx, n)
		}
	}
	return m, nil
}

// enumKey returns the key of the labels of an enum type written ENUM('a', 'b').
func enumKey(typ string) string {
	labels, err := SplitEnum(typ)
	if err != nil {
		return ""
	}
	return strings.Join(labels, "\x00")
}

// MysqlEnumValues returns the labels of the MySQL enum column named enum. The
// labels are read from the type of the column, because MySQL keeps them
// nowhere else.
func MysqlEnumValues(ctx context.Context, enum string) ([]*EnumValue, error) {
	cols, err := mysqlEnumColumns(ctx)
	if err != nil {
		return nil, err
	}
	for _, c := range cols {
		if c.Name != enum {
			continue
		}
		labels, err := SplitEnum(c.DataType)
		if err != nil {
			return nil, fmt.Errorf("reading the labels of enum %s: %w", enum, err)
		}
		v := make([]*EnumValue, len(labels))
		for i, l := range labels {
			v[i] = &EnumValue{EnumValue: l, ConstValue: i + 1}
		}
		return v, nil
	}
	return nil, nil
}

// SplitEnum returns the labels of a MySQL type such as enum('a','b'). A label
// can hold a comma, a doubled quote or a quote escaped with a backslash.
func SplitEnum(typ string) ([]string, error) {
	open, closed := strings.Index(typ, "("), strings.LastIndex(typ, ")")
	if open == -1 || closed < open {
		return nil, fmt.Errorf("splitting %q: no list of labels", typ)
	}
	s := typ[open+1 : closed]
	var labels []string
	var b strings.Builder
	in := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case !in && c == '\'':
			in = true
		case !in && c == ',':
			labels = append(labels, b.String())
			b.Reset()
		case !in:
		case c == '\\' && i+1 < len(s):
			i++
			b.WriteByte(s[i])
		case c == '\'' && i+1 < len(s) && s[i+1] == '\'':
			i++
			b.WriteByte('\'')
		case c == '\'':
			in = false
		default:
			b.WriteByte(c)
		}
	}
	if in {
		return nil, fmt.Errorf("splitting %q: a label is not closed", typ)
	}
	return append(labels, b.String()), nil
}

// Proc is a stored procedure or a function, with one row for each value it
// returns.
type Proc struct {
	ProcID     string `json:"proc_id"`
	ProcName   string `json:"proc_name"`
	ProcType   string `json:"proc_type"`
	ReturnType string `json:"return_type"`
	ReturnName string `json:"return_name"`
	ProcDef    string `json:"proc_def"`
	// IsTable says that the routine returns a table, and the row is one of
	// its columns.
	IsTable bool `json:"is_table"`
	// Language is the language of the body, in lower case, such as plpgsql.
	Language string `json:"language"`
}

// ProcParam is one parameter of a procedure.
type ProcParam struct {
	ParamName string `json:"param_name"`
	ParamType string `json:"param_type"`
}

// Procs returns the procedures and functions of the schema. A routine that
// returns several values, through OUT parameters or a table, has one row for
// each of them, all with the same ID.
func Procs(ctx context.Context) ([]*Proc, error) {
	funcs, err := collect(ctx, dbmeta.Functions, args(ctx, ""))
	if err != nil {
		return nil, err
	}
	params, err := collect(ctx, dbmeta.RoutineParameters, args(ctx, ""))
	if err != nil {
		return nil, err
	}
	sources, err := sourceTexts(ctx)
	if err != nil {
		return nil, err
	}
	var v []*Proc
	for _, f := range funcs {
		if f.Extension.V != "" {
			// CREATE EXTENSION makes the routines of an extension, such as
			// the functions of citext, and they are not the schema's own.
			continue
		}
		kind := strings.ToLower(f.Kind)
		switch kind {
		case "func", "function", "normal", "f":
			kind = "function"
		case "proc", "procedure", "p":
			kind = "procedure"
		case "macro":
			// a scalar macro of DuckDB, which has no types, so its result
			// and its parameters are of the type ANY (D025)
			kind = "function"
			if !f.ResultType.Valid || f.ResultType.V == "" {
				f.ResultType = sql.Null[string]{V: "any", Valid: true}
			}
		default:
			// Aggregates and window functions cannot be called on their own.
			continue
		}
		id := routineID(f.ID, f.Name)
		// the body, which is what the createdb template wraps in a statement
		def := cmp.Or(f.Prosrc.V, f.Source.V, f.Definition.V, sources[sourceKey{f.Name, kind}])
		if strings.EqualFold(f.Kind, "macro") {
			def = macroDef(f.Name, id, def, params)
		}
		p := Proc{
			ProcID:   id,
			ProcName: name(ctx, f.Name),
			ProcType: kind,
			ProcDef:  def,
			Language: strings.ToLower(f.Language),
		}
		var outs int
		for _, rp := range params {
			if routineID(rp.RoutineID, rp.Routine) != id {
				continue
			}
			switch strings.ToLower(rp.Mode) {
			case "out", "inout", "table", "return":
				if strings.ToLower(rp.Mode) == "return" && rp.DataType == "" {
					continue
				}
				r := p
				r.ReturnType, r.ReturnName = rp.DataType, paramName(ctx, rp.Name.V)
				r.IsTable = strings.EqualFold(rp.Mode, "table")
				v = append(v, &r)
				outs++
			}
		}
		if outs != 0 {
			continue
		}
		switch {
		case strings.EqualFold(f.ResultType.V, "table"),
			kind == "function" && (!f.ResultType.Valid || f.ResultType.V == ""):
			// A function that returns a table whose columns dbmeta does not
			// give, such as an Oracle function that returns a TABLE OF
			// NUMBER, has no Go type to return, so no func is written for
			// it. dbmeta gives the columns as table rows where it can, and
			// those rows were read above.
			continue
		case f.ResultType.Valid && f.ResultType.V != "":
			p.ReturnType = f.ResultType.V
		default:
			p.ReturnType = "void"
		}
		v = append(v, &p)
	}
	return v, nil
}

// macroDef returns the statement that makes a DuckDB macro, whose body
// dbmeta gives with no signature.
func macroDef(name, id, body string, params []dbmeta.RoutineParameter) string {
	var in []dbmeta.RoutineParameter
	for _, p := range params {
		if routineID(p.RoutineID, p.Routine) == id {
			in = append(in, p)
		}
	}
	slices.SortFunc(in, func(a, b dbmeta.RoutineParameter) int { return cmp.Compare(a.Ordinal, b.Ordinal) })
	names := make([]string, len(in))
	for i, p := range in {
		names[i] = p.Name.V
	}
	return "CREATE MACRO " + name + "(" + strings.Join(names, ", ") + ") AS " + body
}

// sourceKey names a stored object by its name and its type, such as
// function or procedure.
type sourceKey struct {
	name, typ string
}

// sourceTexts returns the source text of each stored object of the schema, by
// its name and type. Oracle keeps the text of a routine as lines, which dbmeta
// gives as the Source kind, and the lines join to the text that follows CREATE
// OR REPLACE. A dialect with no Source kind gives no text.
func sourceTexts(ctx context.Context) (map[sourceKey]string, error) {
	lines, err := collect(ctx, dbmeta.Source, args(ctx, ""))
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(lines, func(a, b dbmeta.SourceLine) int { return cmp.Compare(a.Line, b.Line) })
	b := make(map[sourceKey]*strings.Builder)
	for _, l := range lines {
		k := sourceKey{l.Name, strings.ToLower(l.Type)}
		if b[k] == nil {
			b[k] = new(strings.Builder)
		}
		b[k].WriteString(l.Text)
	}
	m := make(map[sourceKey]string, len(b))
	for k, sb := range b {
		m[k] = strings.TrimRight(sb.String(), "\n")
	}
	return m, nil
}

// ProcParams returns the input parameters of the routine with the ID.
func ProcParams(ctx context.Context, id string) ([]*ProcParam, error) {
	params, err := collect(ctx, dbmeta.RoutineParameters, args(ctx, ""))
	if err != nil {
		return nil, err
	}
	params = slices.DeleteFunc(params, func(p dbmeta.RoutineParameter) bool {
		switch strings.ToLower(p.Mode) {
		case "in", "inout", "variadic", "":
			return routineID(p.RoutineID, p.Routine) != id
		}
		return true
	})
	slices.SortFunc(params, func(a, b dbmeta.RoutineParameter) int { return cmp.Compare(a.Ordinal, b.Ordinal) })
	v := make([]*ProcParam, len(params))
	for i, p := range params {
		// a parameter with no type, as that of a DuckDB macro, takes any
		// value (D025)
		v[i] = &ProcParam{ParamName: paramName(ctx, p.Name.V), ParamType: cmp.Or(p.DataType, "any")}
	}
	return v, nil
}

// routineID returns the ID of a routine, which is its name where the database
// does not overload one.
func routineID(id sql.Null[string], name string) string {
	if id.Valid && id.V != "" {
		return id.V
	}
	return name
}

// Table is a table or a view.
type Table struct {
	Type      string `json:"type"`
	TableName string `json:"table_name"`
	ManualPk  bool   `json:"manual_pk"`
	ViewDef   string `json:"view_def"`
}

// Tables returns the tables of the schema when typ is table, and the views
// when typ is view.
func Tables(ctx context.Context, typ string) ([]*Table, error) {
	rows, err := collect(ctx, dbmeta.Tables, args(ctx, ""))
	if err != nil {
		return nil, err
	}
	var defs map[string]string
	if typ == "view" {
		views, err := collect(ctx, dbmeta.Views, args(ctx, ""))
		if err != nil {
			return nil, err
		}
		defs = make(map[string]string, len(views))
		for _, w := range views {
			defs[w.Name] = w.Definition.V
		}
	}
	var v []*Table
	for _, r := range rows {
		if tableType(r.Type) != typ {
			continue
		}
		v = append(v, &Table{
			Type:      typ,
			TableName: name(ctx, r.Name),
			ViewDef:   defs[r.Name],
		})
	}
	return v, nil
}

// tableType returns table, view or the empty string for the type that a
// database gives a relation.
// A container is the table of Azure Cosmos DB.
func tableType(typ string) string {
	switch t := strings.ToLower(typ); {
	case strings.Contains(t, "materialized"):
		return ""
	case strings.Contains(t, "view"):
		return "view"
	case t == "table", t == "base table", t == "container", t == "partitioned table",
		strings.HasSuffix(t, " table") && !strings.Contains(t, "temp") && !strings.Contains(t, "foreign") && !strings.Contains(t, "system"):
		return "table"
	}
	return ""
}

// Column is one column of a table.
type Column struct {
	FieldOrdinal int            `json:"field_ordinal"`
	ColumnName   string         `json:"column_name"`
	DataType     string         `json:"data_type"`
	NotNull      bool           `json:"not_null"`
	DefaultValue sql.NullString `json:"default_value"`
	IsPrimaryKey bool           `json:"is_primary_key"`
	Comment      sql.NullString `json:"comment"`
}

// TableColumns returns the columns of a table, in order.
func TableColumns(ctx context.Context, table string) ([]*Column, error) {
	rows, err := columns(ctx, table)
	if err != nil {
		return nil, err
	}
	family := Profile(ctx).Family
	var labeled map[string]string
	v := make([]*Column, len(rows))
	for i, r := range rows {
		typ := r.DataType
		switch {
		case family == dialect.MySQL && isMysqlEnum(typ):
			// The enum is named for the column, as Enums names it.
			typ = r.Name
		case isMysqlEnum(typ):
			// DuckDB writes the labels of an enum type in place of its name.
			if labeled == nil {
				if labeled, err = enumsByLabels(ctx); err != nil {
					return nil, err
				}
			}
			if n, ok := labeled[enumKey(typ)]; ok {
				typ = n
			}
		case family == dialect.Oracle:
			typ = oracleType(typ)
		case family == dialect.SQLServer:
			// A length of max has no number for the type mapping to read.
			typ = strings.NewReplacer("(max)", "", "(MAX)", "").Replace(typ)
		}
		def := r.Default.V
		if _, err := strconv.ParseFloat(def, 64); r.Default.Valid && r.DefaultIsLiteral.V && err != nil {
			// MySQL gives a string default as the value, which a statement
			// must quote.
			quoting, _ := ctx.Value(quotingKey).(dbmeta.Quoting)
			def = dbmeta.QuoteLiteral(def, quoting)
		}
		v[i] = &Column{
			FieldOrdinal: r.Ordinal,
			ColumnName:   name(ctx, r.Name),
			DataType:     typ,
			NotNull:      !r.Nullable || r.PrimaryKey,
			DefaultValue: sql.NullString{String: def, Valid: r.Default.Valid},
			IsPrimaryKey: r.PrimaryKey,
			Comment:      sql.NullString{String: r.Comment.V, Valid: r.Comment.Valid},
		}
	}
	return v, nil
}

// columns returns the dbmeta columns of a table, in order.
func columns(ctx context.Context, table string) ([]dbmeta.Column, error) {
	rows, err := collect(ctx, dbmeta.Columns, args(ctx, table))
	if err != nil {
		return nil, err
	}
	slices.SortFunc(rows, func(a, b dbmeta.Column) int { return cmp.Compare(a.Ordinal, b.Ordinal) })
	return rows, nil
}

// oracleType writes an Oracle type the way the type mapping reads it. The type
// is in lower case, and the CHAR or BYTE of a length is left out. A NUMBER with
// no precision is written NUMBER(0,0). Oracle reads INTEGER as NUMBER(*,0), and
// the precision * is written 0.
func oracleType(typ string) string {
	t := strings.ToLower(typ)
	t = strings.NewReplacer(" char)", ")", " byte)", ")", "number(*,", "number(0,").Replace(t)
	if t == "number" {
		return "number(0,0)"
	}
	return t
}

// Sequence names a column that the database fills itself.
type Sequence struct {
	ColumnName string `json:"column_name"`
}

// TableSequences returns the columns of a table that the database fills
// itself: an identity, an auto increment, a SQLite rowid alias, a column that
// owns a sequence, as a PostgreSQL serial does, or a column whose default
// reads a sequence, as on DuckDB.
func TableSequences(ctx context.Context, table string) ([]*Sequence, error) {
	rows, err := columns(ctx, table)
	if err != nil {
		return nil, err
	}
	var v []*Sequence
	for _, r := range rows {
		if fillsItself(r) {
			v = append(v, &Sequence{ColumnName: name(ctx, r.Name)})
		}
	}
	return v, nil
}

// fillsItself reports whether the database fills a column when an insert
// leaves it out.
func fillsItself(r dbmeta.Column) bool {
	def := strings.ToLower(strings.TrimSpace(r.Default.V))
	return r.Identity.V != "" || r.OwnedSequence.V != "" ||
		(!r.DefaultIsLiteral.V && strings.HasPrefix(def, "nextval("))
}

// ForeignKey is one column of a foreign key.
type ForeignKey struct {
	ForeignKeyName string `json:"foreign_key_name"`
	ColumnName     string `json:"column_name"`
	RefTableName   string `json:"ref_table_name"`
	RefColumnName  string `json:"ref_column_name"`
	KeyID          int    `json:"key_id"`
}

// TableForeignKeys returns the columns of the foreign keys of a table, in key
// order.
func TableForeignKeys(ctx context.Context, table string) ([]*ForeignKey, error) {
	a := args(ctx, table)
	rows, err := collect(ctx, dbmeta.ConstraintColumns, a)
	if err != nil {
		return nil, err
	}
	// A key into another schema is left out, because the generated code holds
	// one schema and has no type for the table it names.
	rows = slices.DeleteFunc(rows, func(r dbmeta.ConstraintColumn) bool {
		return r.ForeignTable.V == "" || (r.ForeignSchema.V != "" && r.ForeignSchema.V != a.Schema)
	})
	slices.SortStableFunc(rows, func(a, b dbmeta.ConstraintColumn) int {
		return cmp.Or(cmp.Compare(a.Constraint, b.Constraint), cmp.Compare(a.Ordinal, b.Ordinal))
	})
	ids := make(map[string]int)
	v := make([]*ForeignKey, len(rows))
	for i, r := range rows {
		id, ok := ids[r.Constraint]
		if !ok {
			id = len(ids) + 1
			ids[r.Constraint] = id
		}
		v[i] = &ForeignKey{
			ForeignKeyName: name(ctx, r.Constraint),
			ColumnName:     name(ctx, r.Name),
			RefTableName:   name(ctx, r.ForeignTable.V),
			RefColumnName:  name(ctx, r.ForeignName.V),
			KeyID:          id,
		}
	}
	return v, nil
}

// Index is an index on a table.
type Index struct {
	IndexName string `json:"index_name"`
	IsUnique  bool   `json:"is_unique"`
	IsPrimary bool   `json:"is_primary"`
}

// TableIndexes returns the indexes of a table.
func TableIndexes(ctx context.Context, table string) ([]*Index, error) {
	rows, err := collect(ctx, dbmeta.Indexes, args(ctx, table))
	if err != nil {
		return nil, err
	}
	v := make([]*Index, len(rows))
	for i, r := range rows {
		v[i] = newIndex(ctx, r)
	}
	return v, nil
}

// newIndex returns the index of a dbmeta index. The index of a primary key is
// unique, though SAP HANA does not mark it so.
func newIndex(ctx context.Context, r dbmeta.Index) *Index {
	return &Index{IndexName: name(ctx, r.Name), IsUnique: r.Unique || r.Primary, IsPrimary: r.Primary}
}

// IndexColumn is one column of an index.
type IndexColumn struct {
	SeqNo      int    `json:"seq_no"`
	Cid        int    `json:"cid"`
	ColumnName string `json:"column_name"`
}

// IndexColumns returns the columns of an index, in index order. An INCLUDE
// column is left out. An index with an expression among its columns has no
// columns, because no field can stand for the expression.
func IndexColumns(ctx context.Context, table, index string) ([]*IndexColumn, error) {
	a := args(ctx, table)
	a.Name = DBName(ctx, index)
	rows, err := collect(ctx, dbmeta.IndexColumns, a)
	if err != nil {
		return nil, err
	}
	rows = slices.DeleteFunc(rows, func(r dbmeta.IndexColumn) bool {
		return r.Index != a.Name || r.Include
	})
	// An index on an expression cannot be looked up by its columns, and an
	// index on a column and an expression is not unique on the column alone.
	if slices.ContainsFunc(rows, func(r dbmeta.IndexColumn) bool { return r.Name.V == "" }) {
		return nil, nil
	}
	slices.SortFunc(rows, func(a, b dbmeta.IndexColumn) int { return cmp.Compare(a.Ordinal, b.Ordinal) })
	v := make([]*IndexColumn, len(rows))
	for i, r := range rows {
		v[i] = &IndexColumn{SeqNo: int(r.Ordinal), Cid: int(r.Ordinal), ColumnName: name(ctx, r.Name.V)}
	}
	return v, nil
}
