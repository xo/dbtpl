package cmd

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"

	"github.com/xo/dbtpl/dialect"
	"github.com/xo/dbtpl/loader"
	xo "github.com/xo/dbtpl/types"
)

// loadQuery loads a query.
func loadQuery(ctx context.Context, set *xo.Set, args *Args) error {
	driver, _, _ := xo.DriverDbSchema(ctx)
	// introspect query if not exec mode
	query, inspect, comments, fields, err := parseQuery(
		ctx,
		args.QueryParams.Query,
		args.QueryParams.Delimiter,
		args.QueryParams.Interpolate,
		args.QueryParams.Trim,
		args.QueryParams.Strip,
	)
	if err != nil {
		return err
	}
	var typeFields []xo.Field
	if !args.QueryParams.Exec {
		// build query type
		typeFields, err = loadQueryFields(
			ctx,
			inspect,
			args.QueryParams.Fields,
			args.QueryParams.AllowNulls,
			args.QueryParams.Flat,
		)
		if err != nil {
			return err
		}
	}
	set.Queries = append(set.Queries, xo.Query{
		Driver:       driver,
		Name:         args.QueryParams.Func,
		Comment:      args.QueryParams.FuncComment,
		Exec:         args.QueryParams.Exec,
		Flat:         args.QueryParams.Flat,
		One:          args.QueryParams.One,
		Interpolate:  args.QueryParams.Interpolate,
		Type:         args.QueryParams.Type,
		TypeComment:  args.QueryParams.TypeComment,
		Fields:       typeFields,
		ManualFields: args.QueryParams.Fields != "",
		Params:       fields,
		Query:        query,
		Comments:     comments,
	})
	return nil
}

// parseQuery parses a query returning the processed query, a query for
// introspection, related comments, and extracted params.
func parseQuery(ctx context.Context, sqlstr, delimiter string, interpolate, trim, strip bool) ([]string, []string, []string, []xo.Field, error) {
	// nth func
	nth, err := loader.NthParam(ctx)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	// build query
	qstr, fields, err := parseQueryFields(
		sqlstr,
		delimiter,
		interpolate,
		true,
		nth,
	)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	// build introspection query, with a value for each parameter that the
	// query reads no rows with: 0 for a number, because LIMIT and TOP do not
	// take NULL, and NULL for any other type
	istr, _, err := parseQueryFields(
		sqlstr,
		delimiter,
		interpolate,
		false,
		func(n int) string {
			if numberRE.MatchString(fields[n].Type.Type) {
				return "0"
			}
			return "NULL"
		},
	)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	// split up query and inspect based on lines
	query, inspect := strings.Split(qstr, "\n"), strings.Split(istr, "\n")
	// trim whitespace if applicable
	if trim {
		for i, line := range query {
			query[i] = strings.TrimSpace(line)
			if i < len(query)-1 {
				query[i] = query[i] + " "
			}
		}
		for i, line := range inspect {
			inspect[i] = strings.TrimSpace(line)
			if i < len(inspect)-1 {
				inspect[i] = inspect[i] + " "
			}
		}
	}
	// build comments
	comments := make([]string, len(query))
	if strip {
		// strip view
		if query, inspect, comments, err = loader.ViewStrip(ctx, query, inspect); err != nil {
			return nil, nil, nil, nil, err
		}
	}
	return query, inspect, comments, fields, nil
}

// parseQueryFields takes a SQL query and looks for strings in the form of
// "<delim><name> <type>[,<option>,...]<delim>", replacing them with the nth
// param value.
//
// The modified query is returned, along with any extracted parameters.
func parseQueryFields(query, delim string, interpolate, paramInterpolate bool, nth func(int) string) (string, []xo.Field, error) {
	// create regexp for delimiter
	placeholderRE, err := regexp.Compile(delim + `[^` + delim[:1] + `]+` + delim)
	if err != nil {
		return "", nil, err
	}
	// grab matches from query string
	matches := placeholderRE.FindAllStringIndex(query, -1)
	// return vals and placeholders
	var fields []xo.Field
	sqlstr, i, last := "", 0, 0
	// loop over matches, extracting each placeholder and splitting to name/type
	for _, m := range matches {
		// extract parameter info
		paramStr := query[m[0]+len(delim) : m[1]-len(delim)]
		p := strings.SplitN(paramStr, " ", 2)
		name, typ := p[0], p[1]
		field := xo.Field{
			Name: name,
			Type: xo.Type{
				Type: typ,
			},
		}
		// parse parameter options if present
		if opts := strings.Split(typ, ","); len(opts) > 1 {
			field.Type.Type = opts[0]
			for _, o := range opts[1:] {
				switch o {
				case "interpolate": // enable interpolation of the variable
					if !interpolate {
						return "", nil, errors.New("query interpolate is not enabled")
					}
					field.Interpolate = true
				case "join": // enable string join of the variable
					field.Join = true
				default:
					return "", nil, fmt.Errorf("unknown option encountered on query parameter %q", paramStr)
				}
			}
		}
		// add to string
		sqlstr = sqlstr + query[last:m[0]]
		// determine if parameter previously defined or not
		prevIndex := index(fields, name)
		if paramInterpolate && field.Interpolate {
			// handle interpolation case
			switch {
			case field.Join:
				name = `strings.Join(` + field.Name + `, "\n")`
			case typ != "string":
				name = field.Name
			}
			sqlstr += "` + " + name + " + `"
		} else {
			n := i
			if prevIndex != -1 {
				n = prevIndex
			} else {
				i++
			}
			sqlstr += nth(n)
		}
		// accumulate if not previously encountered
		if prevIndex == -1 {
			fields = append(fields, field)
		}
		last = m[1]
	}
	// return built query and any remaining
	return sqlstr + query[last:], fields, nil
}

// loadQueryFields loads the query type fields.
func loadQueryFields(ctx context.Context, query []string, fields string, allowNulls, flat bool) ([]xo.Field, error) {
	// introspect or use defined user fields
	f := introspect
	if fields != "" {
		// wrap ...
		f = func(context.Context, []string, bool, bool) ([]xo.Field, error) {
			return splitFields(fields)
		}
	}
	return f(ctx, query, allowNulls, flat)
}

// introspect returns the columns of a query as fields.
//
// Where the database can make a view, it makes a view of the query on one
// connection, reads the columns of the view through dbmeta and drops the view,
// because the catalog says which columns can be NULL. Where it cannot, it asks
// the driver for the columns of a result with no rows.
func introspect(ctx context.Context, query []string, allowNulls, flat bool) ([]xo.Field, error) {
	driver, db, _ := xo.DriverDbSchema(ctx)
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	ctx = loader.WithConn(ctx, conn)
	var cols []*loader.Column
	if loader.Profile(ctx).View {
		cols, err = introspectView(ctx, query)
	} else {
		cols, err = loader.DescribeQuery(ctx, query)
	}
	if err != nil {
		return nil, err
	}
	// process columns
	var fields []xo.Field
	for i, col := range cols {
		name, err := fieldName(i+1, col.ColumnName)
		if err != nil {
			return nil, err
		}
		// get type
		d, err := xo.ParseType(col.DataType, driver)
		if err != nil {
			return nil, err
		}
		if allowNulls {
			d.Nullable = !col.NotNull
		}
		fields = append(fields, xo.Field{
			Name: name,
			Type: d,
		})
	}
	return fields, nil
}

// numberRE matches the Go number types that a query parameter can have.
var numberRE = regexp.MustCompile(`^u?int(8|16|32|64)?$|^float(32|64)$`)

// identRE matches a name that a Go field can be made from. The name must hold
// a letter, because the name of a field starts with one, and _ or _1 has none.
var identRE = regexp.MustCompile(`^(_[0-9_]*)?[A-Za-z][A-Za-z0-9_]*$`)

// callRE matches a call to a function with nothing after it, such as
// count(*), whose name a database gives a column that has no AS.
var callRE = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\s*\(.*\)$`)

// fieldName returns the name of the field for column n of a query, named
// name. A call such as count(*) gives the name of the function. Any other
// name that is not a word with a letter, such as 1, _ or a + b, cannot name a
// Go field, and the column must be named with AS.
func fieldName(n int, name string) (string, error) {
	switch m := callRE.FindStringSubmatch(name); {
	case identRE.MatchString(name):
		return name, nil
	case m != nil:
		return m[1], nil
	}
	return "", fmt.Errorf("column %d of the query, %q, has no name that a Go field can take: name it with AS", n, name)
}

// introspectView makes a view of the query, reads its columns and drops it.
func introspectView(ctx context.Context, query []string) (_ []*loader.Column, err error) {
	// determine prefix, which starts with a letter, because Firebird takes
	// no other first character in a name that is not quoted
	prefix := "xo_"
	if loader.Profile(ctx).Family == dialect.Oracle {
		prefix = "XO$"
	}
	// create random id
	buf := make([]byte, 8)
	for i := range buf {
		buf[i] = letters[rand.IntN(len(letters))]
	}
	id := prefix + string(buf)
	if loader.FoldsUpper(ctx) {
		// the database keeps a name that is not quoted in upper case, as
		// Oracle does, and the columns are read by that name
		id = strings.ToUpper(id)
	}
	// create introspection view
	if _, err := loader.ViewCreate(ctx, id, query); err != nil {
		return nil, err
	}
	// drop the view, even when reading it fails
	defer func() {
		if _, e := loader.ViewTruncate(ctx, id); e != nil && err == nil {
			err = e
		}
		if _, e := loader.ViewDrop(ctx, id); e != nil && err == nil {
			err = e
		}
	}()
	// determine schema the view was created in (if applicable)
	schema, err := loader.ViewSchema(ctx, id)
	switch {
	case err != nil:
		return nil, err
	case schema != "":
		ctx = context.WithValue(ctx, xo.SchemaKey, schema)
	}
	// retrieve column info
	return loader.TableColumns(ctx, id)
}

// letters are used for random IDs.
const letters = "abcdefghijklmnopqrstuvwxyz0123456789"

// splitFields splits s (comma separated) into fields.
func splitFields(s string) ([]xo.Field, error) {
	var fields []xo.Field
	for field := range strings.SplitSeq(s, ",") {
		// process fields
		field = strings.TrimSpace(field)
		name, typ := field, "string"
		if i := strings.Index(field, " "); i != -1 {
			name, typ = field[:i], field[i+1:]
		}
		fields = append(fields, xo.Field{
			Name: name,
			Type: xo.Type{
				Type: typ,
			},
		})
	}
	return fields, nil
}

// index finds index of name in v.
func index(v []xo.Field, name string) int {
	for i := range v {
		if v[i].Name == name {
			return i
		}
	}
	return -1
}
