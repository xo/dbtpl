//go:build dbtpl

package gotpl

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"text/template"

	"github.com/xo/ox/strcase"
	"golang.org/x/tools/imports"
	"mvdan.cc/gofumpt/format"

	"github.com/xo/dbtpl/dialect"
	"github.com/xo/dbtpl/loader"
	xo "github.com/xo/dbtpl/types"
)

// Init registers the template.
func Init(ctx context.Context, f func(xo.TemplateType)) error {
	knownTypes := map[string]bool{
		"bool":            true,
		"string":          true,
		"byte":            true,
		"rune":            true,
		"int":             true,
		"int16":           true,
		"int32":           true,
		"int64":           true,
		"uint":            true,
		"uint8":           true,
		"uint16":          true,
		"uint32":          true,
		"uint64":          true,
		"float32":         true,
		"float64":         true,
		"[]bool":          true,
		"[][]byte":        true,
		"[]float64":       true,
		"[]float32":       true,
		"[]int64":         true,
		"[]int32":         true,
		"[]string":        true,
		"[]byte":          true,
		"pq.BoolArray":    true,
		"pq.ByteArray":    true,
		"pq.Float64Array": true,
		"pq.Float32Array": true,
		"pq.Int64Array":   true,
		"pq.Int32Array":   true,
		"pq.StringArray":  true,
		"pq.GenericArray": true,
	}
	shorts := map[string]string{
		"bool":            "b",
		"string":          "s",
		"byte":            "b",
		"rune":            "r",
		"int":             "i",
		"int16":           "i",
		"int32":           "i",
		"int64":           "i",
		"uint":            "u",
		"uint8":           "u",
		"uint16":          "u",
		"uint32":          "u",
		"uint64":          "u",
		"float32":         "f",
		"float64":         "f",
		"[]bool":          "a",
		"[][]byte":        "a",
		"[]float64":       "a",
		"[]float32":       "a",
		"[]int64":         "a",
		"[]int32":         "a",
		"[]string":        "a",
		"[]byte":          "a",
		"pq.BoolArray":    "a",
		"pq.ByteArray":    "a",
		"pq.Float64Array": "a",
		"pq.Float32Array": "a",
		"pq.Int64Array":   "a",
		"pq.Int32Array":   "a",
		"pq.StringArray":  "a",
		"pq.GenericArray": "a",
	}
	f(xo.TemplateType{
		Modes: []string{"query", "schema"},
		Flags: []xo.Flag{
			{
				ContextKey: NotFirstKey,
				Type:       "bool",
				Desc:       "disable package file (ie. not first generated file)",
				Short:      "2",
			},
			{
				ContextKey: Int32Key,
				Type:       "string",
				Desc:       "int32 type",
				Default:    "int",
			},
			{
				ContextKey: Uint32Key,
				Type:       "string",
				Desc:       "uint32 type",
				Default:    "uint",
			},
			{
				ContextKey: PkgKey,
				Type:       "string",
				Desc:       "package name",
			},
			{
				ContextKey: TagKey,
				Type:       "[]string",
				Desc:       "build tags",
			},
			{
				ContextKey: ImportKey,
				Type:       "[]string",
				Desc:       "package imports",
			},
			{
				ContextKey: UUIDKey,
				Type:       "string",
				Desc:       "uuid type package",
				Default:    "uuid",
			},
			{
				ContextKey: CustomKey,
				Type:       "string",
				Desc:       "package name for custom types",
			},
			{
				ContextKey: ConflictKey,
				Type:       "string",
				Desc:       "name conflict suffix",
				Default:    "Val",
			},
			{
				ContextKey: InitialismKey,
				Type:       "[]string",
				Desc:       "add initialism (e.g. ID, API, URI, ...)",
			},
			{
				ContextKey: EscKey,
				Type:       "[]string",
				Desc:       "escape fields",
				Default:    "none",
				Enums:      []string{"none", "schema", "table", "column", "all"},
			},
			{
				ContextKey: FieldTagKey,
				Type:       "string",
				Desc:       "field tag",
				Short:      "g",
				Default:    `json:"{{ .SQLName }}"`,
			},
			{
				ContextKey: ContextKey,
				Type:       "string",
				Desc:       "context mode",
				Enums:      []string{"only", "disable", "both"},
			},
			{
				ContextKey: InjectKey,
				Type:       "string",
				Desc:       "insert code into generated file headers",
				Default:    "",
			},
			{
				ContextKey: InjectFileKey,
				Type:       "string",
				Desc:       "insert code into generated file headers from a file",
				Default:    "",
			},
			{
				ContextKey: LegacyKey,
				Type:       "bool",
				Desc:       "enables legacy v1 template funcs",
			},
			{
				ContextKey: OracleTypeKey,
				Type:       "string",
				Desc:       "oracle driver type",
				Enums:      []string{"oracle", "ora", "godror"},
			},
		},
		Funcs: func(ctx context.Context, _ string) (template.FuncMap, error) {
			funcs, err := NewFuncs(ctx)
			if err != nil {
				return nil, err
			}
			if Legacy(ctx) {
				addLegacyFuncs(ctx, funcs)
			}
			return funcs, nil
		},
		NewContext: func(ctx context.Context, _ string) context.Context {
			ctx = context.WithValue(ctx, KnownTypesKey, knownTypes)
			ctx = context.WithValue(ctx, ShortsKey, shorts)
			return ctx
		},
		Order: func(ctx context.Context, mode string) []string {
			base := []string{"header", "db"}
			switch mode {
			case "query":
				return append(base, "typedef", "query")
			case "schema":
				return append(base, "enum", "proc", "typedef", "query", "index", "foreignkey")
			}
			return nil
		},
		Pre: func(ctx context.Context, mode string, set *xo.Set, out fs.FS, emit func(xo.Template)) error {
			if err := addInitialisms(ctx); err != nil {
				return err
			}
			files, err := fileNames(ctx, mode, set)
			if err != nil {
				return err
			}
			// If -2 is provided, skip package template outputs as requested.
			// If -a is provided, skip to avoid duplicating the template.
			if !NotFirst(ctx) && !xo.Append(ctx) {
				emit(xo.Template{
					Partial: "db",
					Dest:    "dbtpl.dbtpl.go",
				})
				// If --single is provided, don't generate header for db.dbtpl.go.
				if xo.Single(ctx) == "" {
					files["dbtpl.dbtpl.go"] = true
				}
			}
			if xo.Append(ctx) {
				for filename := range files {
					data, err := fs.ReadFile(out, filename)
					switch {
					case errors.Is(err, fs.ErrNotExist):
						continue
					case err != nil:
						return err
					}
					emit(xo.Template{
						Src:     "{{.Data}}",
						Partial: "header", // ordered first
						Data:    string(data),
						Dest:    filename,
					})
					delete(files, filename)
				}
			}
			for filename := range files {
				emit(xo.Template{
					Partial: "header",
					Dest:    filename,
				})
			}
			return nil
		},
		Process: func(ctx context.Context, mode string, set *xo.Set, emit func(xo.Template)) error {
			if mode == "query" {
				for _, query := range set.Queries {
					if err := emitQuery(ctx, query, emit); err != nil {
						return err
					}
				}
			} else {
				for _, schema := range set.Schemas {
					if err := emitSchema(ctx, schema, emit); err != nil {
						return err
					}
				}
			}
			return nil
		},
		Post: func(ctx context.Context, mode string, files map[string][]byte, emit func(string, []byte)) error {
			for file, content := range files {
				// Run goimports.
				buf, err := imports.Process("", content, nil)
				if err != nil {
					return fmt.Errorf("%s: %w", file, err)
				}
				// Run gofumpt.
				formatted, err := format.Source(buf, format.Options{
					Extra: format.Extra{
						GroupParams:   true,
						ClotheReturns: true,
						BalanceCalls:  true,
					},
				})
				if err != nil {
					return err
				}
				emit(file, formatted)
			}
			return nil
		},
	})
	return nil
}

// fileNames returns a list of file names that will be generated by the
// template based on the parameters and schema.
func fileNames(ctx context.Context, mode string, set *xo.Set) (map[string]bool, error) {
	// In single mode, only the specified file be generated.
	singleFile := xo.Single(ctx)
	if singleFile != "" {
		return map[string]bool{
			singleFile: true,
		}, nil
	}
	// Otherwise, infer filenames from set.
	files := make(map[string]bool)
	addFile := func(filename string) {
		// Filenames are always lowercase.
		filename = strings.ToLower(filename)
		files[filename+ext] = true
	}
	switch mode {
	case "schema":
		for _, schema := range set.Schemas {
			for _, e := range schema.Enums {
				addFile(camelExport(e.Name))
			}
			for _, p := range schema.Procs {
				if hasCursor(p) {
					continue
				}
				goName := camelExport(p.Name)
				if p.Type == "function" {
					addFile("sf_" + goName)
				} else {
					addFile("sp_" + goName)
				}
			}
			for _, t := range schema.Tables {
				addFile(camelExport(singularize(t.Name)))
			}
			for _, v := range schema.Views {
				addFile(camelExport(singularize(v.Name)))
			}
		}
	case "query":
		for _, query := range set.Queries {
			addFile(query.Type)
			if query.Exec {
				// Single mode is handled at the start of the function but it
				// must be used for Exec queries.
				return nil, ErrNoSingle
			}
		}
	default:
		panic("unknown mode: " + mode)
	}
	return files, nil
}

// emitQuery emits the query.
func emitQuery(ctx context.Context, query xo.Query, emit func(xo.Template)) error {
	var table Table
	// build type if needed
	if !query.Exec {
		var err error
		if table, err = buildQueryType(ctx, query); err != nil {
			return err
		}
	}
	// emit type definition
	if !query.Exec && !query.Flat && !xo.Append(ctx) {
		emit(xo.Template{
			Partial:  "typedef",
			Dest:     strings.ToLower(table.GoName) + ext,
			SortType: query.Type,
			SortName: query.Name,
			Data:     table,
		})
	}
	// build query params
	var params []QueryParam
	for _, param := range query.Params {
		params = append(params, QueryParam{
			Name:        param.Name,
			Type:        param.Type.Type,
			Interpolate: param.Interpolate,
			Join:        param.Join,
		})
	}
	// emit query
	emit(xo.Template{
		Partial:  "query",
		Dest:     strings.ToLower(table.GoName) + ext,
		SortType: query.Type,
		SortName: query.Name,
		Data: Query{
			Name:        buildQueryName(query),
			Query:       query.Query,
			Comments:    query.Comments,
			Params:      params,
			One:         query.Exec || query.Flat || query.One,
			Flat:        query.Flat,
			Exec:        query.Exec,
			Interpolate: query.Interpolate,
			Type:        table,
			Comment:     query.Comment,
		},
	})
	return nil
}

func buildQueryType(ctx context.Context, query xo.Query) (Table, error) {
	tf := camelExport
	if query.Flat {
		tf = camel
	}
	var fields []Field
	for _, z := range query.Fields {
		f, err := convertField(ctx, tf, z)
		if err != nil {
			return Table{}, err
		}
		// dont use convertField; the types are already provided by the user
		if query.ManualFields {
			f = Field{
				GoName:  z.Name,
				SQLName: snake(z.Name),
				Type:    z.Type.Type,
			}
		}
		fields = append(fields, f)
	}
	sqlName := snake(query.Type)
	return Table{
		GoName:  query.Type,
		SQLName: sqlName,
		Fields:  fields,
		Comment: query.TypeComment,
	}, nil
}

// buildQueryName builds a name for the query.
func buildQueryName(query xo.Query) string {
	if query.Name != "" {
		return query.Name
	}
	// generate name if not specified
	name := query.Type
	if !query.One {
		name = strcase.Pluralize(name)
	}
	// add params
	if len(query.Params) == 0 {
		name = "Get" + name
	} else {
		name += "By"
		for _, p := range query.Params {
			name += camelExport(p.Name)
		}
	}
	return name
}

// emitSchema emits the xo schema for the template set.
func emitSchema(ctx context.Context, schema xo.Schema, emit func(xo.Template)) error {
	if loader.Profile(ctx).TypesOnly {
		schema = typesOnly(schema)
	}
	// emit enums
	for _, e := range schema.Enums {
		enum := convertEnum(e)
		emit(xo.Template{
			Partial:  "enum",
			Dest:     strings.ToLower(enum.GoName) + ext,
			SortName: enum.GoName,
			Data:     enum,
		})
	}
	// convert tables, so that a routine can see which names the types took
	tables := append(schema.Tables, schema.Views...)
	converted := make([]Table, len(tables))
	taken := make(map[string]bool)
	for i, t := range tables {
		table, err := convertTable(ctx, t)
		if err != nil {
			return err
		}
		if i >= len(schema.Tables) {
			table.View, table.AllFunc = true, "All"+camelExport(t.Name)
			taken[table.AllFunc] = true
		}
		table.Scan = table.View || len(t.Indexes) != 0
		converted[i], taken[table.GoName] = table, true
	}
	for _, e := range schema.Enums {
		taken[convertEnum(e).GoName] = true
	}
	// build procs
	overloadMap := make(map[string][]Proc)
	// procOrder ensures procs are always emitted in alphabetic order for
	// consistency in single mode
	var procOrder []string
	for _, p := range schema.Procs {
		var err error
		if procOrder, err = convertProc(ctx, overloadMap, procOrder, taken, p); err != nil {
			return err
		}
	}
	// emit procs
	for _, name := range procOrder {
		procs := overloadMap[name]
		prefix := "sp_"
		if procs[0].Type == "function" {
			prefix = "sf_"
		}
		// Set flag to change name to their overloaded versions if needed.
		for i := range procs {
			procs[i].Overloaded = len(procs) > 1
		}
		// The file is named for the routine, as fileNames names it, even when
		// its Go name has a suffix.
		emit(xo.Template{
			Dest:     prefix + strings.ToLower(camelExport(procs[0].SQLName)) + ext,
			Partial:  "procs",
			SortName: prefix + name,
			Data:     procs,
		})
	}
	// emit tables
	for n, t := range tables {
		table := converted[n]
		emit(xo.Template{
			Dest:     strings.ToLower(table.GoName) + ext,
			Partial:  "typedef",
			SortType: table.Type,
			SortName: table.GoName,
			Data:     table,
		})
		// emit indexes. Two indexes on the same columns give the same func,
		// and the first one is kept.
		funcs := make(map[string]bool)
		for _, i := range t.Indexes {
			index, err := convertIndex(ctx, table, i)
			if err != nil {
				return err
			}
			if funcs[index.Func] {
				continue
			}
			funcs[index.Func] = true
			emit(xo.Template{
				Dest:     strings.ToLower(table.GoName) + ext,
				Partial:  "index",
				SortType: table.Type,
				SortName: index.SQLName,
				Data:     index,
			})
		}
		// emit fkeys
		for _, fk := range t.ForeignKeys {
			fkey, err := convertFKey(ctx, table, fk)
			if err != nil {
				return err
			}
			emit(xo.Template{
				Dest:     strings.ToLower(table.GoName) + ext,
				Partial:  "foreignkey",
				SortType: table.Type,
				SortName: fkey.SQLName,
				Data:     fkey,
			})
		}
	}
	return nil
}

// typesOnly returns the schema with nothing in it that the template writes a
// func for: no routine, view, key or index. The methods that write a row need
// a primary key, so no column is in one.
func typesOnly(schema xo.Schema) xo.Schema {
	var tables []xo.Table
	for _, t := range schema.Tables {
		var cols []xo.Field
		for _, z := range t.Columns {
			z.IsPrimary = false
			cols = append(cols, z)
		}
		// one at a time, because yaegi cannot assign nil in a list
		t.Columns = cols
		t.Indexes = nil
		t.ForeignKeys = nil
		tables = append(tables, t)
	}
	schema.Tables = tables
	schema.Views = nil
	schema.Procs = nil
	return schema
}

// convertEnum converts a xo.Enum.
func convertEnum(e xo.Enum) Enum {
	var vals []EnumValue
	goName := camelExport(e.Name)
	for _, v := range e.Values {
		name := camelExport(strings.ToLower(v.Name))
		if strings.HasSuffix(name, goName) && goName != name {
			name = strings.TrimSuffix(name, goName)
		}
		vals = append(vals, EnumValue{
			GoName:     name,
			SQLName:    v.Name,
			ConstValue: *v.ConstValue,
		})
	}
	return Enum{
		GoName:  goName,
		SQLName: e.Name,
		Values:  vals,
	}
}

// convertProc converts a xo.Proc. A routine whose Go name a table, a view or
// an enum took gets the suffix Proc or Func. A routine that takes or returns
// a cursor is left out, because database/sql cannot pass one.
func convertProc(ctx context.Context, overloadMap map[string][]Proc, order []string, taken map[string]bool, p xo.Proc) ([]string, error) {
	_, _, schema := xo.DriverDbSchema(ctx)
	if hasCursor(p) {
		return order, nil
	}
	goName := camelExport(p.Name)
	if taken[goName] {
		if p.Type == "function" {
			goName += "Func"
		} else {
			goName += "Proc"
		}
	}
	proc := Proc{
		Type:      p.Type,
		GoName:    goName,
		SQLName:   p.Name,
		Signature: fmt.Sprintf("%s.%s", schema, p.Name),
		Void:      p.Void,
		// a database with no form for a call to a function that returns a
		// table reads one row, as it did before
		Table: p.Table && loader.Profile(ctx).TableFunc != "",
	}
	// proc params
	var types []string
	for _, z := range p.Params {
		f, err := convertField(ctx, camel, z)
		if err != nil {
			return nil, err
		}
		proc.Params = append(proc.Params, f)
		types = append(types, z.Type.Type)
	}
	// add to signature, generate name
	proc.Signature += "(" + strings.Join(types, ", ") + ")"
	proc.OverloadedName = overloadedName(types, proc)
	types = nil
	// proc return, which are the fields of a struct for a table
	nameFn := camel
	if proc.Table {
		nameFn = camelExport
	}
	for _, z := range p.Returns {
		f, err := convertField(ctx, nameFn, z)
		if err != nil {
			return nil, err
		}
		proc.Returns = append(proc.Returns, f)
		types = append(types, z.Type.Type)
	}
	// append signature
	if !p.Void {
		format := " (%s)"
		if len(p.Returns) == 1 {
			format = " %s"
		}
		proc.Signature += fmt.Sprintf(format, strings.Join(types, ", "))
	}
	// add proc
	procs, ok := overloadMap[proc.GoName]
	if !ok {
		order = append(order, proc.GoName)
	}
	overloadMap[proc.GoName] = append(procs, proc)
	return order, nil
}

// hasCursor reports whether a routine takes or returns a cursor.
func hasCursor(p xo.Proc) bool {
	for _, z := range p.Params {
		if isCursor(z.Type.Type) {
			return true
		}
	}
	for _, z := range p.Returns {
		if isCursor(z.Type.Type) {
			return true
		}
	}
	return false
}

// isCursor reports whether a type is a cursor, such as the REF CURSOR of
// Oracle or the refcursor of PostgreSQL.
func isCursor(typ string) bool {
	switch strings.ToLower(typ) {
	case "ref cursor", "sys_refcursor", "refcursor":
		return true
	}
	return false
}

// convertTable converts a xo.Table to a Table.
func convertTable(ctx context.Context, t xo.Table) (Table, error) {
	var cols, pkCols []Field
	for _, z := range t.Columns {
		f, err := convertField(ctx, camelExport, z)
		if err != nil {
			return Table{}, err
		}
		cols = append(cols, f)
		if z.IsPrimary {
			pkCols = append(pkCols, f)
		}
	}
	unique, err := uniqueKey(ctx, t)
	if err != nil {
		return Table{}, err
	}
	return Table{
		GoName:      camelExport(singularize(t.Name)),
		SQLName:     t.Name,
		Fields:      cols,
		PrimaryKeys: pkCols,
		Unique:      unique,
		Manual:      t.Manual,
		Comment:     t.Definition,
	}, nil
}

// uniqueKey returns the columns of the first unique index of a table that is
// not its primary key, and whose columns the insert writes and cannot be
// NULL. An insert reads the key of a row again by them, on a database that
// cannot return the key it made. It returns nil when the table has no such
// index.
func uniqueKey(ctx context.Context, t xo.Table) ([]Field, error) {
	cols := make(map[string]xo.Field, len(t.Columns))
	for _, z := range t.Columns {
		cols[z.Name] = z
	}
	for _, i := range t.Indexes {
		if !i.IsUnique || i.IsPrimary || len(i.Fields) == 0 {
			continue
		}
		var fields []Field
		for _, z := range i.Fields {
			c, ok := cols[z.Name]
			if !ok || c.IsSequence || c.Type.Nullable {
				fields = nil
				break
			}
			f, err := convertField(ctx, camelExport, c)
			if err != nil {
				return nil, err
			}
			fields = append(fields, f)
		}
		if fields != nil {
			return fields, nil
		}
	}
	return nil, nil
}

func convertIndex(ctx context.Context, t Table, i xo.Index) (Index, error) {
	var fields []Field
	for _, z := range i.Fields {
		f, err := convertField(ctx, camelExport, z)
		if err != nil {
			return Index{}, err
		}
		fields = append(fields, f)
	}
	return Index{
		SQLName:   i.Name,
		Func:      camelExport(i.Func),
		Table:     t,
		Fields:    fields,
		IsUnique:  i.IsUnique,
		IsPrimary: i.IsPrimary,
	}, nil
}

func convertFKey(ctx context.Context, t Table, fk xo.ForeignKey) (ForeignKey, error) {
	var fields, refFields []Field
	// convert fields
	for _, f := range fk.Fields {
		field, err := convertField(ctx, camelExport, f)
		if err != nil {
			return ForeignKey{}, err
		}
		fields = append(fields, field)
	}
	// convert ref fields
	for _, f := range fk.RefFields {
		refField, err := convertField(ctx, camelExport, f)
		if err != nil {
			return ForeignKey{}, err
		}
		refFields = append(refFields, refField)
	}
	return ForeignKey{
		GoName:    camelExport(fk.Func),
		SQLName:   fk.Name,
		Table:     t,
		Fields:    fields,
		RefTable:  camelExport(singularize(fk.RefTable)),
		RefFields: refFields,
		RefFunc:   camelExport(fk.RefFunc),
	}, nil
}

func overloadedName(sqlTypes []string, proc Proc) string {
	if len(proc.Params) == 0 {
		return proc.GoName
	}
	var names []string
	// build parameters for proc.
	// if the proc's parameter has no name, use the types of the proc instead
	for i, f := range proc.Params {
		if f.SQLName == fmt.Sprintf("p%d", i) {
			names = append(names, camelExport(strings.Split(sqlTypes[i], " ")...))
			continue
		}
		names = append(names, camelExport(f.GoName))
	}
	if len(names) == 1 {
		return fmt.Sprintf("%sBy%s", proc.GoName, names[0])
	}
	front, last := strings.Join(names[:len(names)-1], ""), names[len(names)-1]
	return fmt.Sprintf("%sBy%sAnd%s", proc.GoName, front, last)
}

func convertField(ctx context.Context, tf transformFunc, f xo.Field) (Field, error) {
	typ, zero, err := goType(ctx, f.Type)
	if err != nil {
		return Field{}, err
	}
	return Field{
		Type:       typ,
		GoName:     tf(f.Name),
		SQLName:    f.Name,
		Zero:       zero,
		IsPrimary:  f.IsPrimary,
		IsSequence: f.IsSequence,
		Comment:    f.Comment,
	}, nil
}

func goType(ctx context.Context, typ xo.Type) (string, string, error) {
	_, _, schema := xo.DriverDbSchema(ctx)
	f, err := loader.GoTypeFor(ctx)
	if err != nil {
		return "", "", err
	}
	return f(typ, schema, Int32(ctx), Uint32(ctx))
}

type transformFunc func(...string) string

func snake(names ...string) string {
	return strcase.CamelToSnake(strings.Join(names, "_"))
}

func camel(names ...string) string {
	return strcase.ForceLowerCamelIdentifier(digitsLast(strings.Join(names, "_")))
}

func camelExport(names ...string) string {
	return strcase.ForceCamelIdentifier(digitsLast(strings.Join(names, "_")))
}

// digitsLast moves the digits at the start of a name to its end, as 1x to
// x_1, because a Go name cannot start with a digit. Without the move, 1x, 2x
// and 3x would all give the name X. A name of only digits, as 2026, gives
// n_2026.
func digitsLast(name string) string {
	rest := strings.TrimLeft(name, "0123456789")
	if rest == name {
		return name
	}
	digits := name[:len(name)-len(rest)]
	if rest = strings.TrimLeft(rest, "_- "); rest == "" {
		return "n_" + digits
	}
	return rest + "_" + digits
}

const ext = ".dbtpl.go"

// Funcs is a set of template funcs.
type Funcs struct {
	// driver is the family of the dialect, which decides the SQL syntax.
	driver string
	// dialect is the dbmeta dialect, which the driver template func tests.
	dialect string
	// profile is what the generator knows about the dialect.
	profile   dialect.Profile
	schema    string
	nth       func(int) string
	first     bool
	pkg       string
	tags      []string
	imports   []string
	conflict  string
	custom    string
	escSchema bool
	escTable  bool
	escColumn bool
	// needsQuote reports whether a name must be quoted to name its object.
	needsQuote func(string) bool
	// quote quotes a name, in the case that the database keeps.
	quote      func(string) string
	fieldtag   *template.Template
	context    string
	inject     string
	oracleType string
	// knownTypes is the collection of known Go types.
	knownTypes map[string]bool
	// shorts is the collection of Go style short names for types, mainly
	// used for use with declaring a func receiver on a type.
	shorts map[string]string
}

// NewFuncs creates custom template funcs for the context.
func NewFuncs(ctx context.Context) (template.FuncMap, error) {
	first := !NotFirst(ctx)
	// parse field tag template
	fieldtag, err := template.New("fieldtag").Parse(FieldTag(ctx))
	if err != nil {
		return nil, err
	}
	// load inject
	inject := Inject(ctx)
	if s := InjectFile(ctx); s != "" {
		buf, err := os.ReadFile(s)
		if err != nil {
			return nil, fmt.Errorf("unable to read file: %w", err)
		}
		inject = string(buf)
	}
	driver, _, schema := xo.DriverDbSchema(ctx)
	nth, err := loader.NthParam(ctx)
	if err != nil {
		return nil, err
	}
	profile := loader.Profile(ctx)
	funcs := &Funcs{
		first:      first,
		driver:     string(profile.Family),
		dialect:    driver,
		profile:    profile,
		schema:     schema,
		nth:        nth,
		pkg:        Pkg(ctx),
		tags:       Tags(ctx),
		imports:    Imports(ctx),
		conflict:   Conflict(ctx),
		custom:     Custom(ctx),
		escSchema:  Esc(ctx, "schema"),
		escTable:   Esc(ctx, "table"),
		escColumn:  Esc(ctx, "column"),
		needsQuote: func(s string) bool { return loader.NeedsQuote(ctx, s) },
		quote:      func(s string) string { return profile.Quote(loader.DBName(ctx, s)) },
		fieldtag:   fieldtag,
		context:    Context(ctx),
		inject:     inject,
		oracleType: OracleType(ctx),
		knownTypes: KnownTypes(ctx),
		shorts:     Shorts(ctx),
	}
	return funcs.FuncMap(), nil
}

// FuncMap returns the func map.
func (f *Funcs) FuncMap() template.FuncMap {
	return template.FuncMap{
		// general
		"first":   f.firstfn,
		"driver":  f.driverfn,
		"family":  f.familyfn,
		"insert":  f.insertfn,
		"upsert":  f.upsertfn,
		"schema":  f.schemafn,
		"pkg":     f.pkgfn,
		"tags":    f.tagsfn,
		"imports": f.importsfn,
		"inject":  f.injectfn,
		// context
		"context":         f.contextfn,
		"context_both":    f.context_both,
		"context_disable": f.context_disable,
		// func and query
		"func_name_context":   f.func_name_context,
		"func_name":           f.func_name_none,
		"insert_key":          f.insert_key,
		"result_name":         f.result_name,
		"func_context":        f.func_context,
		"func":                f.func_none,
		"recv_context":        f.recv_context,
		"recv":                f.recv_none,
		"foreign_key_context": f.foreign_key_context,
		"foreign_key_guard":   f.foreign_key_guard,
		"foreign_key":         f.foreign_key_none,
		"db":                  f.db,
		"query_call":          f.query_call,
		"db_prefix":           f.db_prefix,
		"db_update":           f.db_update,
		"db_named":            f.db_named,
		"named":               f.named,
		"logf":                f.logf,
		"seq":                 f.seq,
		"logf_pkeys":          f.logf_pkeys,
		"logf_update":         f.logf_update,
		// type
		"names":        f.names,
		"names_all":    f.names_all,
		"names_ignore": f.names_ignore,
		"params":       f.params,
		"zero":         f.zero,
		"type":         f.typefn,
		"field":        f.field,
		"short":        f.short,
		// sqlstr funcs
		"querystr": f.querystr,
		"sqlstr":   f.sqlstr,
		// helpers
		"check_name": checkName,
		"eval":       eval,
	}
}

func (f *Funcs) firstfn() bool {
	if f.first {
		f.first = false
		return true
	}
	return false
}

// driverfn returns true if the dialect is any of the passed dialects. A
// dialect is the dburl dialect, such as postgres, cockroachdb or mysql.
func (f *Funcs) driverfn(drivers ...string) bool {
	return slices.Contains(drivers, f.dialect)
}

// familyfn returns true if the family of the dialect is any of the passed
// families: postgres, mysql, sqlite3, sqlserver, oracle or generic.
func (f *Funcs) familyfn(families ...string) bool {
	return slices.Contains(families, f.driver)
}

// insertfn returns true if the dialect reads a key back from an INSERT in any
// of the passed ways, which are the values of [dialect.Insert]. With no
// argument, it returns the way, or the empty string for none.
func (f *Funcs) insertfn(modes ...string) any {
	if len(modes) == 0 {
		return string(f.profile.Insert)
	}
	return slices.Contains(modes, string(f.profile.Insert))
}

// upsertfn returns true if the dialect has an upsert.
func (f *Funcs) upsertfn() bool {
	return f.profile.Upsert != dialect.UpsertNone
}

// schemafn takes a series of names and joins them with the schema name.
func (f *Funcs) schemafn(names ...string) string {
	s := f.schema
	// escape table names
	for i, name := range names {
		if f.escTable || f.needsQuote(name) {
			names[i] = f.quote(name)
		}
	}
	n := strings.Join(names, ".")
	switch {
	case s == "" && n == "":
		return ""
	case !f.profile.Qualify && n == "":
		return f.schema
	case !f.profile.Qualify:
		return n
	case s != "" && n != "":
		if f.escSchema || f.needsQuote(s) {
			s = f.quote(s)
		}
		s += "."
	}
	return s + n
}

// pkgfn returns the package name.
func (f *Funcs) pkgfn() string {
	return f.pkg
}

// tagsfn returns the build constraint of the tags, which joins them with
// &&, so that a file builds only when each tag is set.
func (f *Funcs) tagsfn() string {
	return strings.Join(f.tags, " && ")
}

// importsfn returns the imports.
func (f *Funcs) importsfn() []PackageImport {
	var imports []PackageImport
	for _, s := range f.imports {
		// an import is its package, or its alias, a space and its package
		alias, pkg, ok := strings.Cut(s, " ")
		if !ok {
			alias, pkg = "", s
		}
		pkg = strings.TrimSpace(pkg)
		imports = append(imports, PackageImport{
			Alias: alias,
			Pkg:   strconv.Quote(pkg),
		})
	}
	return imports
}

// contextfn returns true when the context mode is both or only.
func (f *Funcs) contextfn() bool {
	return f.context == "both" || f.context == "only"
}

// context_both returns true with the context mode is both.
func (f *Funcs) context_both() bool {
	return f.context == "both"
}

// context_disable returns true with the context mode is both.
func (f *Funcs) context_disable() bool {
	return f.context == "disable"
}

// injectfn returns the injected content provided from args.
func (f *Funcs) injectfn() string {
	return f.inject
}

// func_name_none builds a func name.
func (f *Funcs) func_name_none(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case Query:
		return x.Name
	case Table:
		if x.View {
			return x.AllFunc
		}
		return x.GoName
	case ForeignKey:
		return x.GoName
	case Proc:
		n := x.GoName
		if x.Overloaded {
			n = x.OverloadedName
		}
		return n
	case Index:
		return x.Func
	}
	return fmt.Sprintf("[[ UNSUPPORTED TYPE 1: %T ]]", v)
}

// result_name returns the name of the type of a row that a function which
// returns a table gives.
func (f *Funcs) result_name(p Proc) string {
	return f.func_name_none(p) + "Result"
}

// func_name_context generates a name for the func.
func (f *Funcs) func_name_context(v any) string {
	switch x := v.(type) {
	case string:
		return nameContext(f.context_both(), x)
	case Query:
		return nameContext(f.context_both(), x.Name)
	case Table:
		if x.View {
			return nameContext(f.context_both(), x.AllFunc)
		}
		return nameContext(f.context_both(), x.GoName)
	case ForeignKey:
		return nameContext(f.context_both(), x.GoName)
	case Proc:
		n := x.GoName
		if x.Overloaded {
			n = x.OverloadedName
		}
		return nameContext(f.context_both(), n)
	case Index:
		return nameContext(f.context_both(), x.Func)
	}
	return fmt.Sprintf("[[ UNSUPPORTED TYPE 2: %T ]]", v)
}

// funcfn builds a func definition.
func (f *Funcs) funcfn(name string, context bool, v any) string {
	var p, r []string
	// seq is the type of the rows of a func that returns an iterator
	var seq string
	if context {
		p = append(p, "ctx context.Context")
	}
	p = append(p, "db DB")
	switch x := v.(type) {
	case Query:
		// params
		for _, z := range x.Params {
			p = append(p, fmt.Sprintf("%s %s", z.Name, z.Type))
		}
		// returns
		switch {
		case x.Exec:
			r = append(r, "sql.Result")
		case x.Flat:
			for _, z := range x.Type.Fields {
				r = append(r, f.typefn(z.Type))
			}
		case x.One:
			r = append(r, "*"+x.Type.GoName)
		default:
			seq = x.Type.GoName
		}
	case Proc:
		// params
		p = append(p, f.params(x.Params, true))
		// returns
		switch {
		case x.Table:
			seq = f.result_name(x)
		case !x.Void:
			for _, ret := range x.Returns {
				r = append(r, f.typefn(ret.Type))
			}
		}
	case Index:
		// params
		p = append(p, f.params(x.Fields, true))
		// returns
		if !x.IsUnique {
			seq = x.Table.GoName
			break
		}
		r = append(r, "*"+x.Table.GoName)
	case Table:
		// the func that reads all the rows of a view
		seq = x.GoName
	default:
		return fmt.Sprintf("[[ UNSUPPORTED TYPE 3: %T ]]", v)
	}
	if seq != "" {
		return fmt.Sprintf("func %s(%s) iter.Seq2[*%s, error]", name, strings.Join(p, ", "), seq)
	}
	r = append(r, "error")
	return fmt.Sprintf("func %s(%s) (%s)", name, strings.Join(p, ", "), strings.Join(r, ", "))
}

// func_context generates a func signature for v with context determined by the
// context mode.
func (f *Funcs) func_context(v any) string {
	return f.funcfn(f.func_name_context(v), f.contextfn(), v)
}

// func_none genarates a func signature for v without context.
func (f *Funcs) func_none(v any) string {
	return f.funcfn(f.func_name_none(v), false, v)
}

// insert_key writes the code that reads the key of a row again by the
// columns of a unique index, for a database that cannot return the key it
// made. It writes nothing when the table has no such index.
func (f *Funcs) insert_key(t Table) string {
	if len(t.Unique) == 0 {
		return ""
	}
	seq := f.seq(t)
	short := f.short(t.GoName)
	var where, args []string
	for i, z := range t.Unique {
		where = append(where, fmt.Sprintf("%s = %s", f.colname(z), f.nth(i)))
		args = append(args, short+"."+z.GoName)
	}
	keystr := "SELECT " + f.colname(seq) + " FROM " + f.schemafn(t.SQLName) + " WHERE " + strings.Join(where, " AND ")
	// one assignment to each, because yaegi gets an assignment to two
	// variables wrong
	call := "db.QueryRow"
	params := append([]string{"keystr"}, args...)
	if f.contextfn() {
		call = "db.QueryRowContext"
		params = append([]string{"ctx"}, params...)
	}
	return strings.Join([]string{
		"// the database cannot return the key it made, so read it again by the",
		"\t// columns of a unique index",
		"\tconst keystr = `" + keystr + "`",
		"\tlogf(" + strings.Join(append([]string{"keystr"}, args...), ", ") + ")",
		fmt.Sprintf("\tif err := %s(%s).Scan(&%s.%s); err != nil {", call, strings.Join(params, ", "), short, seq.GoName),
		"\t\treturn logerror(err)",
		"\t}",
	}, "\n")
}

// recv builds a receiver func definition.
func (f *Funcs) recv(name string, context bool, t Table, v any) string {
	short := f.short(t)
	var p, r []string
	// determine params and return type
	if context {
		p = append(p, "ctx context.Context")
	}
	p = append(p, "db DB")
	switch x := v.(type) {
	case ForeignKey:
		r = append(r, "*"+x.RefTable)
	}
	r = append(r, "error")
	return fmt.Sprintf("func (%s *%s) %s(%s) (%s)", short, t.GoName, name, strings.Join(p, ", "), strings.Join(r, ", "))
}

// recv_context builds a receiver func definition with context determined by
// the context mode.
func (f *Funcs) recv_context(typ any, v any) string {
	switch x := typ.(type) {
	case Table:
		return f.recv(f.func_name_context(v), f.contextfn(), x, v)
	}
	return fmt.Sprintf("[[ UNSUPPORTED TYPE 4: %T ]]", typ)
}

// recv_none builds a receiver func definition without context.
func (f *Funcs) recv_none(typ any, v any) string {
	switch x := typ.(type) {
	case Table:
		return f.recv(f.func_name_none(v), false, x, v)
	}
	return fmt.Sprintf("[[ UNSUPPORTED TYPE 5: %T ]]", typ)
}

func (f *Funcs) foreign_key_context(v any) string {
	var name string
	var p []string
	if f.contextfn() {
		p = append(p, "ctx")
	}
	switch x := v.(type) {
	case ForeignKey:
		name = x.RefFunc
		if f.context_both() {
			name += "Context"
		}
		// add params
		p = append(p, "db", f.convertTypes(x))
	default:
		return fmt.Sprintf("[[ UNSUPPORTED TYPE 6: %T ]]", v)
	}
	return fmt.Sprintf("%s(%s)", name, strings.Join(p, ", "))
}

func (f *Funcs) foreign_key_none(v any) string {
	var name string
	var p []string
	switch x := v.(type) {
	case ForeignKey:
		name = x.RefFunc
		p = append(p, "context.Background()", "db", f.convertTypes(x))
	default:
		return fmt.Sprintf("[[ UNSUPPORTED TYPE 7: %T ]]", v)
	}
	return fmt.Sprintf("%s(%s)", name, strings.Join(p, ", "))
}

// db generates a db.<name>Context(ctx, sqlstr, ...)
func (f *Funcs) db(name string, v ...any) string {
	// params
	var p []any
	if f.contextfn() {
		name += "Context"
		p = append(p, "ctx")
	}
	p = append(p, "sqlstr")
	return fmt.Sprintf("db.%s(%s)", name, f.names("", append(p, v...)...))
}

// query_call generates a call of fn, which is queryRows or queryRow, that
// reads the rows of sqlstr with the func scan and the params of v.
func (f *Funcs) query_call(fn, scan string, v any) string {
	var p []string
	if f.contextfn() {
		p = append(p, "ctx")
	}
	p = append(p, "db", scan, "sqlstr")
	switch x := v.(type) {
	case Index:
		p = append(p, f.params(x.Fields, false))
	case Proc:
		if s := f.params(x.Params, false); s != "" {
			p = append(p, s)
		}
	case Query:
		if s := f.names("", x); s != "" {
			p = append(p, s)
		}
	case Table:
		// the rows of a table or view take no params
		return fmt.Sprintf("%s(%s)", fn, strings.Join(p, ", "))
	default:
		return fmt.Sprintf("[[ UNSUPPORTED TYPE 32: %T ]]", v)
	}
	return fmt.Sprintf("%s(%s)", fn, strings.Join(p, ", "))
}

// db_prefix generates a db.<name>Context(ctx, sqlstr, <prefix>.param, ...).
//
// Will skip the specific parameters based on the type provided.
func (f *Funcs) db_prefix(name string, skip bool, vs ...any) string {
	var prefix string
	var params []any
	for i, v := range vs {
		var ignore []string
		switch x := v.(type) {
		case string:
			params = append(params, x)
		case Table:
			prefix = f.short(x.GoName) + "."
			// skip primary keys
			if skip {
				for _, field := range x.Fields {
					if field.IsSequence {
						ignore = append(ignore, field.GoName)
					}
				}
			}
			p := f.names_ignore(prefix, v, ignore...)
			// p is "" when no columns are present except for primary key
			// params
			if p != "" {
				params = append(params, p)
			}
		default:
			return fmt.Sprintf("[[ UNSUPPORTED TYPE 8 (%d): %T ]]", i, v)
		}
	}
	return f.db(name, params...)
}

// db_update generates a db.<name>Context(ctx, sqlstr, regularparams,
// primaryparams)
func (f *Funcs) db_update(name string, v any) string {
	var ignore, p []string
	switch x := v.(type) {
	case Table:
		prefix := f.short(x.GoName) + "."
		for _, pk := range x.PrimaryKeys {
			ignore = append(ignore, pk.GoName)
		}
		p = append(p, f.names_ignore(prefix, x, ignore...), f.names(prefix, x.PrimaryKeys))
	default:
		return fmt.Sprintf("[[ UNSUPPORTED TYPE 9: %T ]]", v)
	}
	return f.db(name, strings.Join(p, ", "))
}

// db_named generates a db.<name>Context(ctx, sql.Named(name, res)...)
func (f *Funcs) db_named(name string, v any) string {
	var p []string
	switch x := v.(type) {
	case Proc:
		for _, z := range x.Params {
			p = append(p, f.named(z.SQLName, f.param(z, false), false))
		}
		for _, z := range x.Returns {
			p = append(p, f.named(z.SQLName, "&"+z.GoName, true))
		}
	default:
		return fmt.Sprintf("[[ UNSUPPORTED TYPE 10: %T ]]", v)
	}
	return f.db(name, strings.Join(p, ", "))
}

func (f *Funcs) named(name, value string, out bool) string {
	switch {
	case out && f.driver == "oracle" && (f.oracleType == "oracle" || f.oracleType == "ora"):
		return fmt.Sprintf("sql.Out{Dest: %s}", value)
	case out:
		return fmt.Sprintf("sql.Named(%q, sql.Out{Dest: %s})", name, value)
	}
	return fmt.Sprintf("sql.Named(%q, %s)", name, value)
}

func (f *Funcs) logf_pkeys(v any) string {
	p := []string{"sqlstr"}
	switch x := v.(type) {
	case Table:
		p = append(p, f.names(f.short(x.GoName)+".", x.PrimaryKeys))
	}
	return fmt.Sprintf("logf(%s)", strings.Join(p, ", "))
}

func (f *Funcs) logf(v any, ignore ...any) string {
	var ignoreNames []string
	p := []string{"sqlstr"}
	// build ignore list
	for i, x := range ignore {
		switch z := x.(type) {
		case string:
			ignoreNames = append(ignoreNames, z)
		case Field:
			ignoreNames = append(ignoreNames, z.GoName)
		case []Field:
			for _, f := range z {
				ignoreNames = append(ignoreNames, f.GoName)
			}
		default:
			return fmt.Sprintf("[[ UNSUPPORTED TYPE 11 (%d): %T ]]", i, x)
		}
	}
	// add fields
	switch x := v.(type) {
	case Table:
		p = append(p, f.names_ignore(f.short(x.GoName)+".", x, ignoreNames...))
	default:
		return fmt.Sprintf("[[ UNSUPPORTED TYPE 12: %T ]]", v)
	}
	return fmt.Sprintf("logf(%s)", strings.Join(p, ", "))
}

// seq returns the field of a table whose value the database makes, which an
// insert leaves out and reads back. It is the first primary key when no
// field is a sequence.
func (f *Funcs) seq(t Table) Field {
	for _, field := range t.Fields {
		if field.IsSequence {
			return field
		}
	}
	return t.PrimaryKeys[0]
}

func (f *Funcs) logf_update(v any) string {
	var ignore []string
	p := []string{"sqlstr"}
	switch x := v.(type) {
	case Table:
		prefix := f.short(x.GoName) + "."
		for _, pk := range x.PrimaryKeys {
			ignore = append(ignore, pk.GoName)
		}
		p = append(p, f.names_ignore(prefix, x, ignore...), f.names(prefix, x.PrimaryKeys))
	default:
		return fmt.Sprintf("[[ UNSUPPORTED TYPE 13: %T ]]", v)
	}
	return fmt.Sprintf("logf(%s)", strings.Join(p, ", "))
}

// names generates a list of names.
func (f *Funcs) namesfn(all bool, prefix string, z ...any) string {
	var names []string
	for i, v := range z {
		switch x := v.(type) {
		case string:
			names = append(names, x)
		case Query:
			for _, p := range x.Params {
				if !all && p.Interpolate {
					continue
				}
				names = append(names, prefix+p.Name)
			}
		case Table:
			for _, p := range x.Fields {
				names = append(names, prefix+checkName(p.GoName))
			}
		case []Field:
			for _, p := range x {
				names = append(names, prefix+checkName(p.GoName))
			}
		case Proc:
			if params := f.params(x.Params, false); params != "" {
				names = append(names, params)
			}
		case Index:
			names = append(names, f.params(x.Fields, false))
		default:
			names = append(names, fmt.Sprintf("/* UNSUPPORTED TYPE 14 (%d): %T */", i, v))
		}
	}
	return strings.Join(names, ", ")
}

// names generates a list of names (excluding certain ones such as interpolated
// names).
func (f *Funcs) names(prefix string, z ...any) string {
	return f.namesfn(false, prefix, z...)
}

// names_all generates a list of all names.
func (f *Funcs) names_all(prefix string, z ...any) string {
	return f.namesfn(true, prefix, z...)
}

// names_ignore generates a list of all names, ignoring fields that match the value in ignore.
func (f *Funcs) names_ignore(prefix string, v any, ignore ...string) string {
	m := make(map[string]bool)
	for _, n := range ignore {
		m[n] = true
	}
	var vals []Field
	switch x := v.(type) {
	case Table:
		for _, p := range x.Fields {
			if m[p.GoName] {
				continue
			}
			vals = append(vals, p)
		}
	case []Field:
		for _, p := range x {
			if m[p.GoName] {
				continue
			}
			vals = append(vals, p)
		}
	default:
		return fmt.Sprintf("[[ UNSUPPORTED TYPE 15: %T ]]", v)
	}
	return f.namesfn(true, prefix, vals)
}

// querystr generates a querystr for the specified query and any accompanying
// comments.
func (f *Funcs) querystr(v any) string {
	var interpolate bool
	var query, comments []string
	switch x := v.(type) {
	case Query:
		interpolate, query, comments = x.Interpolate, x.Query, x.Comments
	default:
		return fmt.Sprintf("const sqlstr = [[ UNSUPPORTED TYPE 16: %T ]]", v)
	}
	typ := "const"
	if interpolate {
		typ = "var"
	}
	var lines []string
	for i, q := range query {
		line := "`" + q + "`"
		if i != len(query)-1 {
			line += " + "
			// keep the newline between two lines, unless -M joined them
			// with a space, and always after a -- comment, which runs to
			// the end of its line
			if !strings.HasSuffix(q, " ") || strings.Contains(q, "--") {
				line += `"\n" + `
			}
		}
		if s := strings.TrimSpace(comments[i]); s != "" {
			line += "// " + s
		}
		lines = append(lines, line)
	}
	sqlstr := stripRE.ReplaceAllString(strings.Join(lines, "\n"), " ")
	return fmt.Sprintf("%s sqlstr = %s", typ, sqlstr)
}

var stripRE = regexp.MustCompile(`\s+\+\s+` + "``")

func (f *Funcs) sqlstr(typ string, v any) string {
	var lines []string
	switch typ {
	case "insert_manual":
		lines = f.sqlstr_insert_manual(v)
	case "insert":
		lines = f.sqlstr_insert(v)
	case "update":
		lines = f.sqlstr_update(v)
	case "upsert":
		lines = f.sqlstr_upsert(v)
	case "delete":
		lines = f.sqlstr_delete(v)
	case "proc":
		lines = f.sqlstr_proc(v)
	case "index":
		lines = f.sqlstr_index(v)
	case "all":
		lines = f.sqlstr_all(v)
	default:
		return fmt.Sprintf("const sqlstr = `UNKNOWN QUERY TYPE: %s`", typ)
	}
	return fmt.Sprintf("const sqlstr = `%s`", strings.Join(lines, "` +\n\t`"))
}

// sqlstr_insert_base builds an INSERT query
// If not all, sequence columns are skipped.
func (f *Funcs) sqlstr_insert_base(all bool, v any) []string {
	switch x := v.(type) {
	case Table:
		// build names and values
		var n int
		var fields, vals []string
		for _, z := range x.Fields {
			if z.IsSequence && !all {
				continue
			}
			fields, vals = append(fields, f.colname(z)), append(vals, f.nth(n))
			n++
		}
		return []string{
			"INSERT INTO " + f.schemafn(x.SQLName) + " (",
			strings.Join(fields, ", "),
			") VALUES (",
			strings.Join(vals, ", "),
			")",
		}
	}
	return []string{fmt.Sprintf("[[ UNSUPPORTED TYPE 17: %T ]]", v)}
}

// sqlstr_insert_manual builds an INSERT query that inserts all fields.
func (f *Funcs) sqlstr_insert_manual(v any) []string {
	return f.sqlstr_insert_base(true, v)
}

// sqlstr_insert builds an INSERT query, skipping the sequence field with
// applicable RETURNING clause for generated primary key fields.
func (f *Funcs) sqlstr_insert(v any) []string {
	switch x := v.(type) {
	case Table:
		var seq Field
		var count int
		for _, field := range x.Fields {
			if field.IsSequence {
				seq = field
			} else {
				count++
			}
		}
		lines := f.sqlstr_insert_base(false, v)
		// add return clause
		switch f.profile.Insert {
		case dialect.InsertReturningInto:
			switch f.oracleType {
			case "oracle", "ora":
				lines[len(lines)-1] += ` RETURNING ` + f.colname(seq) + ` INTO ` + f.nth(count)
			case "godror":
				lines[len(lines)-1] += ` RETURNING ` + f.colname(seq) + ` /*LASTINSERTID*/ INTO :pk`
			default:
				return []string{fmt.Sprintf("[[ UNSUPPORTED ORACLE TYPE: %s]]", f.oracleType)}
			}
		case dialect.InsertReturning:
			lines[len(lines)-1] += ` RETURNING ` + f.colname(seq)
		case dialect.InsertThenReturn:
			lines[len(lines)-1] += ` THEN RETURN ` + f.colname(seq)
		case dialect.InsertScopeIdentity:
			lines[len(lines)-1] += "; SELECT ID = CONVERT(BIGINT, SCOPE_IDENTITY())"
		}
		return lines
	}
	return []string{fmt.Sprintf("[[ UNSUPPORTED TYPE 18: %T ]]", v)}
}

// sqlstr_update_base builds an UPDATE query, using primary key fields as the WHERE
// clause, adding prefix.
//
// When prefix is empty, the WHERE clause will be in the form of name = $1.
// When prefix is non-empty, the WHERE clause will be in the form of name = <PREFIX>name.
//
// Similarly, when prefix is empty, the table's name is added after UPDATE,
// otherwise it is omitted.
func (f *Funcs) sqlstr_update_base(prefix string, v any) (int, []string) {
	switch x := v.(type) {
	case Table:
		// build names and values
		var n int
		var list []string
		for _, z := range x.Fields {
			if z.IsPrimary {
				continue
			}
			name, param := f.colname(z), f.nth(n)
			if prefix != "" {
				param = prefix + name
			}
			list = append(list, fmt.Sprintf("%s = %s", name, param))
			n++
		}
		name := ""
		if prefix == "" {
			name = f.schemafn(x.SQLName) + " "
		}
		return n, []string{
			"UPDATE " + name + "SET ",
			strings.Join(list, ", ") + " ",
		}
	}
	return 0, []string{fmt.Sprintf("[[ UNSUPPORTED TYPE 19: %T ]]", v)}
}

// sqlstr_update builds an UPDATE query, using primary key fields as the WHERE
// clause.
func (f *Funcs) sqlstr_update(v any) []string {
	// build pkey vals
	switch x := v.(type) {
	case Table:
		var list []string
		n, lines := f.sqlstr_update_base("", v)
		for i, z := range x.PrimaryKeys {
			list = append(list, fmt.Sprintf("%s = %s", f.colname(z), f.nth(n+i)))
		}
		return append(lines, "WHERE "+strings.Join(list, " AND "))
	}
	return []string{fmt.Sprintf("[[ UNSUPPORTED TYPE 20: %T ]]", v)}
}

func (f *Funcs) sqlstr_upsert(v any) []string {
	switch x := v.(type) {
	case Table:
		// build insert
		lines := f.sqlstr_insert_base(true, x)
		switch f.profile.Upsert {
		case dialect.UpsertOnConflict:
			return append(lines, f.sqlstr_upsert_postgres_sqlite(x)...)
		case dialect.UpsertOnDuplicateKey:
			return append(lines, f.sqlstr_upsert_mysql(x)...)
		case dialect.UpsertMerge:
			return f.sqlstr_upsert_sqlserver_oracle(x)
		case dialect.UpsertUpdateOrInsert:
			// Firebird: UPDATE OR INSERT INTO t (..) VALUES (..) MATCHING (key)
			lines[0] = "UPDATE OR " + lines[0]
			return append(lines, " MATCHING ("+f.keyNames(x)+")")
		case dialect.UpsertWithPrimaryKey:
			// SAP HANA: UPSERT t (..) VALUES (..) WITH PRIMARY KEY
			lines[0] = "UPSERT " + strings.TrimPrefix(lines[0], "INSERT INTO ")
			return append(lines, " WITH PRIMARY KEY")
		}
	}
	return []string{fmt.Sprintf("[[ UNSUPPORTED TYPE 21 %s: %T ]]", f.driver, v)}
}

// keyNames returns the names of the columns of the primary key of a table,
// joined with commas.
func (f *Funcs) keyNames(t Table) string {
	var names []string
	for _, z := range t.PrimaryKeys {
		names = append(names, f.colname(z))
	}
	return strings.Join(names, ", ")
}

// sqlstr_upsert_postgres_sqlite builds an uspert query for postgres and sqlite
//
// INSERT (..) VALUES (..) ON CONFLICT DO UPDATE SET ...
func (f *Funcs) sqlstr_upsert_postgres_sqlite(v any) []string {
	switch x := v.(type) {
	case Table:
		// add conflict and update
		var conflicts []string
		for _, f := range x.PrimaryKeys {
			conflicts = append(conflicts, f.SQLName)
		}
		lines := []string{" ON CONFLICT (" + strings.Join(conflicts, ", ") + ") DO "}
		_, update := f.sqlstr_update_base("EXCLUDED.", v)
		return append(lines, update...)
	}
	return []string{fmt.Sprintf("[[ UNSUPPORTED TYPE 22: %T ]]", v)}
}

// sqlstr_upsert_mysql builds an uspert query for mysql
//
// INSERT (..) VALUES (..) ON DUPLICATE KEY UPDATE SET ...
func (f *Funcs) sqlstr_upsert_mysql(v any) []string {
	switch x := v.(type) {
	case Table:
		lines := []string{" ON DUPLICATE KEY UPDATE "}
		var list []string
		i := len(x.Fields)
		for _, z := range x.Fields {
			if z.IsSequence {
				continue
			}
			name := f.colname(z)
			list = append(list, fmt.Sprintf("%s = VALUES(%s)", name, name))
			i++
		}
		return append(lines, strings.Join(list, ", "))
	}
	return []string{fmt.Sprintf("[[ UNSUPPORTED TYPE 23: %T ]]", v)}
}

// sqlstr_upsert_sqlserver_oracle builds an upsert query for sqlserver
//
// MERGE [table] AS target USING (SELECT [pkeys]) AS source ...
func (f *Funcs) sqlstr_upsert_sqlserver_oracle(v any) []string {
	switch x := v.(type) {
	case Table:
		var lines []string
		// merge [table]...
		switch f.driver {
		case "sqlserver":
			lines = []string{"MERGE " + f.schemafn(x.SQLName) + " AS t "}
		case "oracle":
			// Oracle needs INTO, and takes no AS before the alias
			lines = []string{"MERGE INTO " + f.schemafn(x.SQLName) + " t "}
		default:
			lines = []string{"MERGE INTO " + f.schemafn(x.SQLName) + " AS t "}
		}
		// using (select ..)
		var fields, predicate []string
		for i, field := range x.Fields {
			fields = append(fields, fmt.Sprintf("%s %s", f.nth(i), field.SQLName))
		}
		for _, field := range x.PrimaryKeys {
			predicate = append(predicate, fmt.Sprintf("s.%s = t.%s", field.SQLName, field.SQLName))
		}
		// closing part for select
		var closing string
		switch f.driver {
		case "oracle":
			closing = `FROM DUAL ) s `
		default:
			closing = `) AS s `
		}
		// Oracle needs the condition in parentheses
		on := `ON ` + strings.Join(predicate, " AND ") + " "
		if f.driver == "oracle" {
			on = `ON (` + strings.Join(predicate, " AND ") + ") "
		}
		lines = append(lines, `USING (`,
			`SELECT `+strings.Join(fields, ", ")+" ",
			closing,
			on)
		// build param lists
		var updateParams, insertParams, insertVals []string
		for _, field := range x.Fields {
			// sequences are always managed by db
			if field.IsSequence {
				continue
			}
			// primary keys
			if !field.IsPrimary {
				updateParams = append(updateParams, fmt.Sprintf("t.%s = s.%s", field.SQLName, field.SQLName))
			}
			insertParams = append(insertParams, field.SQLName)
			insertVals = append(insertVals, "s."+field.SQLName)
		}
		// SQL Server needs a semicolon at the end of a MERGE, and Oracle
		// refuses one, as a driver of another database can
		end := ")"
		if f.driver == "sqlserver" {
			end = ");"
		}
		// when matched then update...
		lines = append(lines,
			`WHEN MATCHED THEN `, `UPDATE SET `,
			strings.Join(updateParams, ", ")+" ",
			`WHEN NOT MATCHED THEN `,
			`INSERT (`,
			strings.Join(insertParams, ", "),
			`) VALUES (`,
			strings.Join(insertVals, ", "),
			end,
		)
		return lines
	}
	return []string{fmt.Sprintf("[[ UNSUPPORTED TYPE 24: %T ]]", v)}
}

// sqlstr_delete builds a DELETE query for the primary keys.
func (f *Funcs) sqlstr_delete(v any) []string {
	switch x := v.(type) {
	case Table:
		// names and values
		var list []string
		for i, z := range x.PrimaryKeys {
			list = append(list, fmt.Sprintf("%s = %s", f.colname(z), f.nth(i)))
		}
		return []string{
			"DELETE FROM " + f.schemafn(x.SQLName) + " ",
			"WHERE " + strings.Join(list, " AND "),
		}
	}
	return []string{fmt.Sprintf("[[ UNSUPPORTED TYPE 25: %T ]]", v)}
}

// sqlstr_index builds a index fields.
func (f *Funcs) sqlstr_index(v any) []string {
	switch x := v.(type) {
	case Index:
		// build table fieldnames
		var fields []string
		for _, z := range x.Table.Fields {
			fields = append(fields, f.colname(z))
		}
		// index fields
		var list []string
		for i, z := range x.Fields {
			list = append(list, fmt.Sprintf("%s = %s", f.colname(z), f.nth(i)))
		}
		return []string{
			"SELECT ",
			strings.Join(fields, ", ") + " ",
			"FROM " + f.schemafn(x.Table.SQLName) + " ",
			"WHERE " + strings.Join(list, " AND "),
		}
	}
	return []string{fmt.Sprintf("[[ UNSUPPORTED TYPE 26: %T ]]", v)}
}

// sqlstr_all builds a SELECT of all the rows of a table or view.
func (f *Funcs) sqlstr_all(v any) []string {
	switch x := v.(type) {
	case Table:
		var fields []string
		for _, z := range x.Fields {
			fields = append(fields, f.colname(z))
		}
		return []string{
			"SELECT ",
			strings.Join(fields, ", ") + " ",
			"FROM " + f.schemafn(x.SQLName),
		}
	}
	return []string{fmt.Sprintf("[[ UNSUPPORTED TYPE 31: %T ]]", v)}
}

// sqlstr_proc builds a stored procedure call.
func (f *Funcs) sqlstr_proc(v any) []string {
	switch x := v.(type) {
	case Proc:
		if x.Type == "function" {
			return f.sqlstr_func(v)
		}
		// sql string format
		format := f.profile.Call
		if format == "" {
			return []string{fmt.Sprintf("[[ UNSUPPORTED PROCEDURE CALL FOR %s ]]", f.dialect)}
		}
		// build params list; add return fields for orcle
		l := x.Params
		if f.driver == "oracle" {
			l = append(l, x.Returns...)
		}
		var list []string
		for i, field := range l {
			s := f.nth(i)
			if f.driver == "oracle" {
				s = ":" + field.SQLName
			}
			list = append(list, s)
		}
		// dont prefix with schema for oracle
		name := f.schemafn(x.SQLName)
		if f.driver == "oracle" {
			name = x.SQLName
		}
		return []string{
			fmt.Sprintf(format, name, strings.Join(list, ", ")),
		}
	}
	return []string{fmt.Sprintf("[[ UNSUPPORTED TYPE 27: %T ]]", v)}
}

func (f *Funcs) sqlstr_func(v any) []string {
	switch x := v.(type) {
	case Proc:
		format := f.profile.Func
		if x.Table {
			format = f.profile.TableFunc
		}
		var list []string
		l := x.Params
		for i := range l {
			list = append(list, f.nth(i))
		}
		return []string{
			fmt.Sprintf(format, f.schemafn(x.SQLName), strings.Join(list, ", ")),
		}
	}
	return []string{fmt.Sprintf("[[ UNSUPPORTED TYPE 28: %T ]]", v)}
}

// convertTypes generates the conversions to convert the foreign key field
// types to their respective referenced field types.
func (f *Funcs) convertTypes(fkey ForeignKey) string {
	var p []string
	for i := range fkey.Fields {
		field := fkey.Fields[i]
		refField := fkey.RefFields[i]
		expr := f.short(fkey.Table) + "." + field.GoName
		// types match, can match
		if field.Type == refField.Type {
			p = append(p, expr)
			continue
		}
		// convert types
		typ := field.Type
		if payload, ok := nullPayload(typ); ok {
			expr += "." + payload
			typ = payload
		}
		if !strings.EqualFold(typ, typeBase(refField.Type)) {
			expr = refField.Type + "(" + expr + ")"
		}
		p = append(p, expr)
	}
	return strings.Join(p, ", ")
}

// foreign_key_guard generates a check for each nullable field of a foreign
// key, which returns [sql.ErrNoRows] when the field is null, because a null
// key refers to no row.
func (f *Funcs) foreign_key_guard(fkey ForeignKey) string {
	var s string
	for _, field := range fkey.Fields {
		if _, ok := nullPayload(field.Type); ok {
			s += "if !" + f.short(fkey.Table) + "." + field.GoName + ".Valid {\n\t\treturn nil, sql.ErrNoRows\n\t}\n\t"
		}
	}
	return s
}

// nullPayload returns the name of the field that holds the value of a
// nullable type, such as Int64 for sql.NullInt64 and V for sql.Null[T].
func nullPayload(typ string) (string, bool) {
	if strings.HasPrefix(typ, "sql.Null[") {
		return "V", true
	}
	base := typeBase(typ)
	if len(base) > 4 && strings.HasPrefix(base, "Null") {
		return base[4:], true
	}
	return "", false
}

// typeBase returns a type name without its package, such as UUID for
// uuid.UUID.
func typeBase(typ string) string {
	if i := strings.LastIndex(typ, "."); i != -1 {
		return typ[i+1:]
	}
	return typ
}

// params converts a list of fields into their named Go parameters, skipping
// any Field with Name contained in ignore. addType will cause the go Type to
// be added after each variable name. addPrefix will cause the returned string
// to be prefixed with ", " if the generated string is not empty.
//
// Any field name encountered will be checked against goReservedNames, and will
// have its name substituted by its corresponding looked up value.
//
// Used to present a comma separated list of Go variable names for use with as
// either a Go func parameter list, or in a call to another Go func.
// (ie, ", a, b, c, ..." or ", a T1, b T2, c T3, ...").
func (f *Funcs) params(fields []Field, addType bool) string {
	var vals []string
	for _, field := range fields {
		vals = append(vals, f.param(field, addType))
	}
	return strings.Join(vals, ", ")
}

func (f *Funcs) param(field Field, addType bool) string {
	n := strings.Split(strcase.CamelToSnake(field.GoName), "_")
	s := strings.ToLower(n[0]) + field.GoName[len(n[0]):]
	// check go reserved names
	if r, ok := goReservedNames[strings.ToLower(s)]; ok {
		s = r
	}
	// add the go type
	if addType {
		s += " " + f.typefn(field.Type)
	}
	// add to vals
	return s
}

// zero generates a zero list.
func (f *Funcs) zero(z ...any) string {
	var zeroes []string
	for i, v := range z {
		switch x := v.(type) {
		case string:
			zeroes = append(zeroes, x)
		case Table:
			for _, p := range x.Fields {
				zeroes = append(zeroes, f.zero(p))
			}
		case []Field:
			for _, p := range x {
				zeroes = append(zeroes, f.zero(p))
			}
		case Field:
			if _, ok := f.knownTypes[x.Type]; ok || x.Zero == "nil" {
				zeroes = append(zeroes, x.Zero)
				break
			}
			zeroes = append(zeroes, f.typefn(x.Type)+"{}")
		default:
			zeroes = append(zeroes, fmt.Sprintf("/* UNSUPPORTED TYPE 29 (%d): %T */", i, v))
		}
	}
	return strings.Join(zeroes, ", ")
}

// typefn generates the Go type, prefixing the custom package name if applicable.
func (f *Funcs) typefn(typ string) string {
	if strings.Contains(typ, ".") {
		return typ
	}
	var prefix string
	for strings.HasPrefix(typ, "[]") {
		typ = typ[2:]
		prefix += "[]"
	}
	if _, ok := f.knownTypes[typ]; ok || f.custom == "" {
		return prefix + typ
	}
	return prefix + f.custom + "." + typ
}

// field generates a field definition for a struct.
func (f *Funcs) field(field Field) (string, error) {
	buf := new(bytes.Buffer)
	if err := f.fieldtag.Funcs(f.FuncMap()).Execute(buf, field); err != nil {
		return "", err
	}
	var tag string
	if s := buf.String(); s != "" {
		tag = " `" + s + "`"
	}

	comment := field.SQLName
	if field.Comment != "" {
		comment = field.Comment
	}

	return fmt.Sprintf("\t%s %s%s // %s", field.GoName, f.typefn(field.Type), tag, comment), nil
}

// short generates a safe Go identifier for typ. typ is first checked
// against shorts, and if not found, then the value is calculated and
// stored in the shorts for future use.
//
// A short is the concatenation of the lowercase of the first character in
// the words comprising the name. For example, "MyCustomName" will have have
// the short of "mcn".
//
// If a generated short conflicts with a Go reserved name or a name used in
// the templates, then the corresponding value in goReservedNames map will be
// used.
//
// Generated shorts that have conflicts with any scopeConflicts member will
// have nameConflictSuffix appended.
func (f *Funcs) short(v any) string {
	var n string
	switch x := v.(type) {
	case string:
		n = x
	case Table:
		n = x.GoName
	default:
		return fmt.Sprintf("[[ UNSUPPORTED TYPE 30: %T ]]", v)
	}
	// check short name map
	name, ok := f.shorts[n]
	if !ok {
		// calc the short name
		var u []string
		for _, s := range strings.Split(strings.ToLower(strcase.CamelToSnake(n)), "_") {
			if len(s) > 0 && s != "id" {
				u = append(u, s[:1])
			}
		}
		// ensure no name conflict
		name = checkName(strings.Join(u, ""))
		// store back to short name map
		f.shorts[n] = name
	}
	// append suffix if conflict exists
	if _, ok := templateReservedNames[name]; ok {
		name += f.conflict
	}
	return name
}

// colname returns the ColumnName of a field escaped if needed.
func (f *Funcs) colname(z Field) string {
	if f.escColumn || f.needsQuote(z.SQLName) {
		return f.quote(z.SQLName)
	}
	return z.SQLName
}

func checkName(name string) string {
	if n, ok := goReservedNames[name]; ok {
		return n
	}
	return name
}

// eval evalutates a template s against v.
func eval(v any, s string) (string, error) {
	tpl, err := template.New(fmt.Sprintf("[EVAL %q]", s)).Parse(s)
	if err != nil {
		return "", err
	}
	buf := new(bytes.Buffer)
	if err := tpl.Execute(buf, v); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// templateReservedNames are the template reserved names.
var templateReservedNames = map[string]bool{
	// variables
	"ctx":  true,
	"db":   true,
	"err":  true,
	"log":  true,
	"logf": true,
	"res":  true,
	"rows": true,

	// packages
	"context": true,
	"csv":     true,
	"driver":  true,
	"errors":  true,
	"fmt":     true,
	"regexp":  true,
	"sql":     true,
	"strings": true,
	"time":    true,
	"uuid":    true,
}

// goReservedNames is a map of of go reserved names to "safe" names.
var goReservedNames = map[string]string{
	"break":       "brk",
	"case":        "cs",
	"chan":        "chn",
	"const":       "cnst",
	"continue":    "cnt",
	"default":     "def",
	"defer":       "dfr",
	"else":        "els",
	"fallthrough": "flthrough",
	"for":         "fr",
	"func":        "fn",
	"go":          "goVal",
	"goto":        "gt",
	"if":          "ifVal",
	"import":      "imp",
	"interface":   "iface",
	"map":         "mp",
	"package":     "pkg",
	"range":       "rnge",
	"return":      "ret",
	"select":      "slct",
	"struct":      "strct",
	"switch":      "swtch",
	"type":        "typ",
	"var":         "vr",
	// go types
	"error":      "e",
	"bool":       "b",
	"string":     "str",
	"byte":       "byt",
	"rune":       "r",
	"uintptr":    "uptr",
	"int":        "i",
	"int8":       "i8",
	"int16":      "i16",
	"int32":      "i32",
	"int64":      "i64",
	"uint":       "u",
	"uint8":      "u8",
	"uint16":     "u16",
	"uint32":     "u32",
	"uint64":     "u64",
	"float32":    "z",
	"float64":    "f",
	"complex64":  "c",
	"complex128": "c128",
}

// nameContext adds suffix Context to name.
func nameContext(context bool, name string) string {
	if context {
		return name + "Context"
	}
	return name
}

// Context keys.
var (
	AppendKey     xo.ContextKey = "append"
	KnownTypesKey xo.ContextKey = "known-types"
	ShortsKey     xo.ContextKey = "shorts"
	NotFirstKey   xo.ContextKey = "not-first"
	Int32Key      xo.ContextKey = "int32"
	Uint32Key     xo.ContextKey = "uint32"
	PkgKey        xo.ContextKey = "pkg"
	TagKey        xo.ContextKey = "tag"
	ImportKey     xo.ContextKey = "import"
	UUIDKey       xo.ContextKey = "uuid"
	CustomKey     xo.ContextKey = "custom"
	ConflictKey   xo.ContextKey = "conflict"
	InitialismKey xo.ContextKey = "initialism"
	EscKey        xo.ContextKey = "esc"
	FieldTagKey   xo.ContextKey = "field-tag"
	ContextKey    xo.ContextKey = "context"
	InjectKey     xo.ContextKey = "inject"
	InjectFileKey xo.ContextKey = "inject-file"
	LegacyKey     xo.ContextKey = "legacy"
	OracleTypeKey xo.ContextKey = "oracle-type"
)

// KnownTypes returns known-types from the context.
func KnownTypes(ctx context.Context) map[string]bool {
	m, _ := ctx.Value(KnownTypesKey).(map[string]bool)
	return m
}

// Shorts retruns shorts from the context.
func Shorts(ctx context.Context) map[string]string {
	m, _ := ctx.Value(ShortsKey).(map[string]string)
	return m
}

// NotFirst returns not-first from the context.
func NotFirst(ctx context.Context) bool {
	b, _ := ctx.Value(NotFirstKey).(bool)
	return b
}

// Int32 returns int32 from the context.
func Int32(ctx context.Context) string {
	s, _ := ctx.Value(Int32Key).(string)
	return s
}

// Uint32 returns uint32 from the context.
func Uint32(ctx context.Context) string {
	s, _ := ctx.Value(Uint32Key).(string)
	return s
}

// Pkg returns pkg from the context.
func Pkg(ctx context.Context) string {
	s, _ := ctx.Value(PkgKey).(string)
	if s == "" {
		s = filepath.Base(xo.Out(ctx))
	}
	return s
}

// Tags returns tags from the context.
func Tags(ctx context.Context) []string {
	v, _ := ctx.Value(TagKey).([]string)
	// build tags
	var tags []string
	for _, tag := range v {
		if tag != "" {
			tags = append(tags, tag)
		}
	}
	return tags
}

// Imports returns package imports from the context.
func Imports(ctx context.Context) []string {
	v, _ := ctx.Value(ImportKey).([]string)
	// build imports
	var imports []string
	for _, s := range v {
		if s != "" {
			imports = append(imports, s)
		}
	}
	// add uuid import
	if s, _ := ctx.Value(UUIDKey).(string); s != "" {
		imports = append(imports, s)
	}
	// add the package of the types of the driver, which goimports removes
	// from a file that does not use it
	if s := loader.Profile(ctx).Import; s != "" {
		imports = append(imports, s)
	}
	return imports
}

// Custom returns the custom package from the context.
func Custom(ctx context.Context) string {
	s, _ := ctx.Value(CustomKey).(string)
	return s
}

// Conflict returns conflict from the context.
func Conflict(ctx context.Context) string {
	s, _ := ctx.Value(ConflictKey).(string)
	return s
}

// Esc indicates if esc should be escaped based from the context.
func Esc(ctx context.Context, esc string) bool {
	v, _ := ctx.Value(EscKey).([]string)
	return !slices.Contains(v, "none") && (slices.Contains(v, "all") || slices.Contains(v, esc))
}

// FieldTag returns field-tag from the context.
func FieldTag(ctx context.Context) string {
	s, _ := ctx.Value(FieldTagKey).(string)
	return s
}

// Context returns context from the context.
func Context(ctx context.Context) string {
	s, _ := ctx.Value(ContextKey).(string)
	return s
}

// Inject returns inject from the context.
func Inject(ctx context.Context) string {
	s, _ := ctx.Value(InjectKey).(string)
	return s
}

// InjectFile returns inject-file from the context.
func InjectFile(ctx context.Context) string {
	s, _ := ctx.Value(InjectFileKey).(string)
	return s
}

// Legacy returns legacy from the context.
func Legacy(ctx context.Context) bool {
	b, _ := ctx.Value(LegacyKey).(bool)
	return b
}

// OracleType returns oracle-type from the context.
func OracleType(ctx context.Context) string {
	s, _ := ctx.Value(OracleTypeKey).(string)
	return s
}

// addInitialisms adds the initialisms of the context to those of strcase.
func addInitialisms(ctx context.Context) error {
	var v []string
	for _, s := range ctx.Value(InitialismKey).([]string) {
		if s != "" {
			v = append(v, s)
		}
	}
	return strcase.Defaults.Add(v...)
}

// singularize returns s with its last word in the singular.
func singularize(s string) string {
	return strcase.Singularize(s)
}

// EnumValue is a enum value template.
type EnumValue struct {
	GoName     string
	SQLName    string
	ConstValue int
}

// Enum is a enum type template.
type Enum struct {
	GoName  string
	SQLName string
	Values  []EnumValue
	Comment string
}

// Proc is a stored procedure template.
type Proc struct {
	Type           string
	GoName         string
	OverloadedName string
	SQLName        string
	Signature      string
	Params         []Field
	Returns        []Field
	Void           bool
	Table          bool
	Overloaded     bool
	Comment        string
}

// Table is a type (ie, table/view/custom query) template.
type Table struct {
	Type        string
	GoName      string
	SQLName     string
	PrimaryKeys []Field
	Fields      []Field
	Unique      []Field
	Manual      bool
	Comment     string
	// View is true for a view, which gets a func that reads all its rows.
	View bool
	// AllFunc is the name of the func that reads all the rows of a view.
	AllFunc string
	// Scan is true when a func reads rows of the table, so that its scan
	// func is written.
	Scan bool
}

// ForeignKey is a foreign key template.
type ForeignKey struct {
	GoName    string
	SQLName   string
	Table     Table
	Fields    []Field
	RefTable  string
	RefFields []Field
	RefFunc   string
	Comment   string
}

// Index is an index template.
type Index struct {
	SQLName   string
	Func      string
	Table     Table
	Fields    []Field
	IsUnique  bool
	IsPrimary bool
	Comment   string
}

// Field is a field template.
type Field struct {
	GoName     string
	SQLName    string
	Type       string
	Zero       string
	IsPrimary  bool
	IsSequence bool
	Comment    string
}

// QueryParam is a custom query parameter template.
type QueryParam struct {
	Name        string
	Type        string
	Interpolate bool
	Join        bool
}

// Query is a custom query template.
type Query struct {
	Name        string
	Query       []string
	Comments    []string
	Params      []QueryParam
	One         bool
	Flat        bool
	Exec        bool
	Interpolate bool
	Type        Table
	Comment     string
}

// PackageImport holds information about a Go package import.
type PackageImport struct {
	Alias string
	Pkg   string
}

// String satisfies the fmt.Stringer interface.
func (v PackageImport) String() string {
	if v.Alias != "" {
		return fmt.Sprintf("%s %q", v.Alias, v.Pkg)
	}
	return fmt.Sprintf("%q", v.Pkg)
}

//--------------------------------------------------------------------------------------------
// legacy funcs

// addLegacyFuncs adds the legacy template funcs.
func addLegacyFuncs(ctx context.Context, funcs template.FuncMap) {
	nth, err := loader.NthParam(ctx)
	if err != nil {
		return
	}
	// colnames creates a list of the column names found in fields, excluding any
	// Field with Name contained in ignoreNames.
	//
	// Used to present a comma separated list of column names, that can be used in
	// a SELECT, or UPDATE, or other SQL clause requiring an list of identifiers
	// (ie, "field_1, field_2, field_3, ...").
	funcs["colnames"] = func(fields []*Field, ignoreNames ...string) string {
		ignore := map[string]bool{}
		for _, n := range ignoreNames {
			ignore[n] = true
		}
		str := ""
		i := 0
		for _, f := range fields {
			if ignore[f.SQLName] {
				continue
			}
			if i != 0 {
				str = str + ", "
			}
			str = str + f.SQLName
			i++
		}
		return str
	}
	// colnamesmulti creates a list of the column names found in fields, excluding any
	// Field with Name contained in ignoreNames.
	//
	// Used to present a comma separated list of column names, that can be used in
	// a SELECT, or UPDATE, or other SQL clause requiring an list of identifiers
	// (ie, "field_1, field_2, field_3, ...").
	funcs["colnamesmulti"] = func(fields []*Field, ignoreNames []*Field) string {
		ignore := map[string]bool{}
		for _, f := range ignoreNames {
			ignore[f.SQLName] = true
		}
		str := ""
		i := 0
		for _, f := range fields {
			if ignore[f.SQLName] {
				continue
			}
			if i != 0 {
				str = str + ", "
			}
			str = str + f.SQLName
			i++
		}
		return str
	}
	// colnamesquery creates a list of the column names in fields as a query and
	// joined by sep, excluding any Field with Name contained in ignoreNames.
	//
	// Used to create a list of column names in a WHERE clause (ie, "field_1 = $1
	// AND field_2 = $2 AND ...") or in an UPDATE clause (ie, "field = $1, field =
	// $2, ...").
	funcs["colnamesquery"] = func(fields []*Field, sep string, ignoreNames ...string) string {
		ignore := map[string]bool{}
		for _, n := range ignoreNames {
			ignore[n] = true
		}
		str := ""
		i := 0
		for _, f := range fields {
			if ignore[f.SQLName] {
				continue
			}
			if i != 0 {
				str = str + sep
			}
			str = str + f.SQLName + " = " + nth(i)
			i++
		}
		return str
	}
	// colnamesquerymulti creates a list of the column names in fields as a query and
	// joined by sep, excluding any Field with Name contained in the slice of fields in ignoreNames.
	//
	// Used to create a list of column names in a WHERE clause (ie, "field_1 = $1
	// AND field_2 = $2 AND ...") or in an UPDATE clause (ie, "field = $1, field =
	// $2, ...").
	funcs["colnamesquerymulti"] = func(fields []*Field, sep string, startCount int, ignoreNames []*Field) string {
		ignore := map[string]bool{}
		for _, f := range ignoreNames {
			ignore[f.SQLName] = true
		}
		str := ""
		i := startCount
		for _, f := range fields {
			if ignore[f.SQLName] {
				continue
			}
			if i > startCount {
				str = str + sep
			}
			str = str + f.SQLName + " = " + nth(i)
			i++
		}
		return str
	}
	// colprefixnames creates a list of the column names found in fields with the
	// supplied prefix, excluding any Field with Name contained in ignoreNames.
	//
	// Used to present a comma separated list of column names with a prefix. Used in
	// a SELECT, or UPDATE (ie, "t.field_1, t.field_2, t.field_3, ...").
	funcs["colprefixnames"] = func(fields []*Field, prefix string, ignoreNames ...string) string {
		ignore := map[string]bool{}
		for _, n := range ignoreNames {
			ignore[n] = true
		}
		str := ""
		i := 0
		for _, f := range fields {
			if ignore[f.SQLName] {
				continue
			}
			if i != 0 {
				str = str + ", "
			}
			str = str + prefix + "." + f.SQLName
			i++
		}
		return str
	}
	// colvals creates a list of value place holders for fields excluding any Field
	// with Name contained in ignoreNames.
	//
	// Used to present a comma separated list of column place holders, used in a
	// SELECT or UPDATE statement (ie, "$1, $2, $3 ...").
	funcs["colvals"] = func(fields []*Field, ignoreNames ...string) string {
		ignore := map[string]bool{}
		for _, n := range ignoreNames {
			ignore[n] = true
		}
		str := ""
		i := 0
		for _, f := range fields {
			if ignore[f.SQLName] {
				continue
			}
			if i != 0 {
				str = str + ", "
			}
			str = str + nth(i)
			i++
		}
		return str
	}
	// colvalsmulti creates a list of value place holders for fields excluding any Field
	// with Name contained in ignoreNames.
	//
	// Used to present a comma separated list of column place holders, used in a
	// SELECT or UPDATE statement (ie, "$1, $2, $3 ...").
	funcs["colvalsmulti"] = func(fields []*Field, ignoreNames []*Field) string {
		ignore := map[string]bool{}
		for _, f := range ignoreNames {
			ignore[f.SQLName] = true
		}
		str := ""
		i := 0
		for _, f := range fields {
			if ignore[f.SQLName] {
				continue
			}
			if i != 0 {
				str = str + ", "
			}
			str = str + nth(i)
			i++
		}
		return str
	}
	// fieldnames creates a list of field names from fields of the adding the
	// provided prefix, and excluding any Field with Name contained in ignoreNames.
	//
	// Used to present a comma separated list of field names, ie in a Go statement
	// (ie, "t.Field1, t.Field2, t.Field3 ...")
	funcs["fieldnames"] = func(fields []*Field, prefix string, ignoreNames ...string) string {
		ignore := map[string]bool{}
		for _, n := range ignoreNames {
			ignore[n] = true
		}
		str := ""
		i := 0
		for _, f := range fields {
			if ignore[f.SQLName] {
				continue
			}
			if i != 0 {
				str = str + ", "
			}
			str = str + prefix + "." + f.SQLName
			i++
		}
		return str
	}
	// fieldnamesmulti creates a list of field names from fields of the adding the
	// provided prefix, and excluding any Field with the slice contained in ignoreNames.
	//
	// Used to present a comma separated list of field names, ie in a Go statement
	// (ie, "t.Field1, t.Field2, t.Field3 ...")
	funcs["fieldnamesmulti"] = func(fields []*Field, prefix string, ignoreNames []*Field) string {
		ignore := map[string]bool{}
		for _, f := range ignoreNames {
			ignore[f.SQLName] = true
		}
		str := ""
		i := 0
		for _, f := range fields {
			if ignore[f.SQLName] {
				continue
			}
			if i != 0 {
				str = str + ", "
			}
			str = str + prefix + "." + f.SQLName
			i++
		}
		return str
	}
	// colcount returns the 1-based count of fields, excluding any Field with Name
	// contained in ignoreNames.
	//
	// Used to get the count of fields, and useful for specifying the last SQL
	// parameter.
	funcs["colcount"] = func(fields []*Field, ignoreNames ...string) int {
		ignore := map[string]bool{}
		for _, n := range ignoreNames {
			ignore[n] = true
		}
		i := 1
		for _, f := range fields {
			if ignore[f.SQLName] {
				continue
			}
			i++
		}
		return i
	}
	// goparamlist converts a list of fields into their named Go parameters,
	// skipping any Field with Name contained in ignoreNames. addType will cause
	// the go Type to be added after each variable name. addPrefix will cause the
	// returned string to be prefixed with ", " if the generated string is not
	// empty.
	//
	// Any field name encountered will be checked against goReservedNames, and will
	// have its name substituted by its corresponding looked up value.
	//
	// Used to present a comma separated list of Go variable names for use with as
	// either a Go func parameter list, or in a call to another Go func.
	// (ie, ", a, b, c, ..." or ", a T1, b T2, c T3, ...").
	funcs["goparamlist"] = func(fields []*Field, addPrefix bool, addType bool, ignoreNames ...string) string {
		ignore := map[string]bool{}
		for _, n := range ignoreNames {
			ignore[n] = true
		}
		i := 0
		var vals []string
		for _, f := range fields {
			if ignore[f.SQLName] {
				continue
			}
			s := "v" + strconv.Itoa(i)
			if len(f.SQLName) > 0 {
				n := strings.Split(strcase.CamelToSnake(f.SQLName), "_")
				s = strings.ToLower(n[0]) + f.SQLName[len(n[0]):]
			}
			// add the go type
			if addType {
				s += " " + f.Type
			}
			// add to vals
			vals = append(vals, s)
			i++
		}
		// concat generated values
		str := strings.Join(vals, ", ")
		if addPrefix && str != "" {
			return ", " + str
		}
		return str
	}
	// convext generates the Go conversion for f in order for it to be assignable
	// to t.
	//
	// FIXME: this should be a better name, like "goconversion" or some such.
	funcs["convext"] = func(prefix string, f *Field, t *Field) string {
		expr := prefix + "." + f.SQLName
		if f.Type == t.Type {
			return expr
		}
		ft := f.Type
		if strings.HasPrefix(ft, "sql.Null") {
			expr = expr + "." + f.Type[8:]
			ft = strings.ToLower(f.Type[8:])
		}
		if t.Type != ft {
			expr = t.Type + "(" + expr + ")"
		}
		return expr
	}
	// getstartcount returns a starting count for numbering columns in queries
	funcs["getstartcount"] = func(fields []*Field, pkFields []*Field) int {
		return len(fields) - len(pkFields)
	}
}

var ErrNoSingle = errors.New("in query exec mode, --single (-S) must be provided")
