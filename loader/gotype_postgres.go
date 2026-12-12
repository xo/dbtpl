package loader

import (
	"strings"

	xo "github.com/xo/dbtpl/types"
)

// PostgresGoType maps a PostgreSQL type to a Go type and its zero value. An
// array is a Go slice, which pgx reads and writes, and NULL is a nil slice.
func PostgresGoType(d xo.Type, schema, itype, _ string) (string, string, error) {
	goType, zero, err := postgresGoType(d, schema, itype)
	if err != nil || !d.IsArray {
		return goType, zero, err
	}
	if arr, ok := pgArrays[goType]; ok {
		return arr, "nil", nil
	}
	// pgx reads and writes the text of any other array, such as an array
	// of an enum or of inet
	return "[]string", "nil", nil
}

// postgresGoType maps a PostgreSQL type, or the element of an array, to a Go
// type and its zero value.
func postgresGoType(d xo.Type, schema, itype string) (string, string, error) {
	// SETOF -> []T
	if strings.HasPrefix(d.Type, "SETOF ") {
		d.Type = d.Type[len("SETOF "):]
		goType, _, err := postgresGoType(d, schema, itype)
		if err != nil {
			return "", "", err
		}
		return "[]" + goType, "nil", nil
	}
	// The element of an array is not itself an array.
	typNullable := d.Nullable && !d.IsArray
	// special type handling
	typ := d.Type
	switch {
	case typ == `"char"`:
		typ = "char"
	case strings.HasPrefix(typ, "information_schema."):
		switch strings.TrimPrefix(typ, "information_schema.") {
		case "cardinal_number":
			typ = "integer"
		case "character_data", "sql_identifier", "yes_or_no":
			typ = "character varying"
		case "time_stamp":
			typ = "timestamp with time zone"
		}
	}
	var goType, zero string
	switch typ {
	case "boolean":
		goType, zero = "bool", "false"
		if typNullable {
			goType, zero = "sql.NullBool", "sql.NullBool{}"
		}
	case "bpchar", "character varying", "character", "inet", "money", "text", "name",
		// a range, which the driver gives as its text, such as [1,10)
		"int4range", "int8range", "numrange", "daterange", "tsrange", "tstzrange",
		"int4multirange", "int8multirange", "nummultirange", "datemultirange", "tsmultirange", "tstzmultirange",
		// the geometric, network and text search types, and the others
		// that the driver gives as their text
		"box", "circle", "line", "lseg", "path", "point", "polygon",
		"cidr", "macaddr", "macaddr8",
		"tsquery", "tsvector",
		"jsonpath", "pg_lsn", "pg_snapshot", "txid_snapshot",
		// an hstore, whose type an extension adds and pgx does not know
		"hstore",
		// a time of day, which has no date for a time.Time
		"time with time zone", "time without time zone",
		// a bit string, which the driver gives as its text, such as 101
		"bit", "bit varying":
		goType, zero = "string", `""`
		if typNullable {
			goType, zero = "sql.NullString", "sql.NullString{}"
		}
	case "smallint":
		goType, zero = "int16", "0"
		if typNullable {
			goType, zero = "sql.NullInt64", "sql.NullInt64{}"
		}
	case "integer":
		goType, zero = itype, "0"
		if typNullable {
			goType, zero = "sql.NullInt64", "sql.NullInt64{}"
		}
	case "bigint":
		goType, zero = "int64", "0"
		if typNullable {
			goType, zero = "sql.NullInt64", "sql.NullInt64{}"
		}
	case "real":
		goType, zero = "float32", "0.0"
		if typNullable {
			goType, zero = "sql.NullFloat64", "sql.NullFloat64{}"
		}
	case "double precision", "numeric":
		goType, zero = "float64", "0.0"
		if typNullable {
			goType, zero = "sql.NullFloat64", "sql.NullFloat64{}"
		}
	case "date", "timestamp with time zone", "timestamp without time zone":
		goType, zero = "time.Time", "time.Time{}"
		if typNullable {
			goType, zero = "sql.NullTime", "sql.NullTime{}"
		}
	case "any", "bytea", "interval", "json", "jsonb", "xml":
		// TODO: write custom type for interval marshaling
		// TODO: marshalling for json types
		goType, zero = "[]byte", "nil"
	case "uuid":
		goType, zero = "uuid.UUID", "uuid.UUID{}"
		if typNullable {
			// the uuid package of the standard library has no null type
			goType, zero = "sql.Null[uuid.UUID]", "sql.Null[uuid.UUID]{}"
		}
	default:
		goType, zero = schemaType(d.Type, typNullable, schema)
	}
	return goType, zero, nil
}

// pgArrays maps the Go type of an element to the Go type of its array.
var pgArrays = map[string]string{
	"bool":      "[]bool",
	"[]byte":    "[][]byte",
	"float64":   "[]float64",
	"float32":   "[]float32",
	"int64":     "[]int64",
	"int32":     "[]int32",
	"int":       "[]int",
	"int16":     "[]int16",
	"string":    "[]string",
	"time.Time": "[]time.Time",
	"uuid.UUID": "[]uuid.UUID",
}
