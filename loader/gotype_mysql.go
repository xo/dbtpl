package loader

import (
	"regexp"

	xo "github.com/xo/dbtpl/types"
)

// MysqlGoType parse a mysql type into a Go type based on the column
// definition.
func MysqlGoType(d xo.Type, schema, itype, utype string) (string, string, error) {
	var goType, zero string
	switch d.Type {
	case "bit":
		// The driver gives a bit value as its bytes, high byte first, which
		// database/sql cannot convert to a bool or an integer.
		goType, zero = "[]byte", "nil"
	case "bool", "boolean":
		goType, zero = "bool", "false"
		if d.Nullable {
			goType, zero = "sql.NullBool", "sql.NullBool{}"
		}
	case "char", "varchar", "tinytext", "text", "mediumtext", "longtext":
		goType, zero = "string", `""`
		if d.Nullable {
			goType, zero = "sql.NullString", "sql.NullString{}"
		}
	case "tinyint":
		switch {
		case d.Prec == 1 && !d.Nullable: // force tinyint(1) as bool
			goType, zero = "bool", "false"
		case d.Prec == 1 && d.Nullable:
			goType, zero = "sql.NullBool", "sql.NullBool{}"
		case d.Nullable:
			goType, zero = "sql.NullInt64", "sql.NullInt64{}"
		default:
			goType, zero = "int8", "0"
		}
	case "smallint", "year":
		goType, zero = "int16", "0"
		if d.Nullable {
			goType, zero = "sql.NullInt64", "sql.NullInt64{}"
		}
	case "mediumint", "int", "integer":
		goType, zero = itype, "0"
		if d.Nullable {
			goType, zero = "sql.NullInt64", "sql.NullInt64{}"
		}
	case "bigint":
		goType, zero = "int64", "0"
		if d.Nullable {
			goType, zero = "sql.NullInt64", "sql.NullInt64{}"
		}
	case "float":
		goType, zero = "float32", "0.0"
		if d.Nullable {
			goType, zero = "sql.NullFloat64", "sql.NullFloat64{}"
		}
	case "decimal", "double":
		goType, zero = "float64", "0.0"
		if d.Nullable {
			goType, zero = "sql.NullFloat64", "sql.NullFloat64{}"
		}
	case "binary", "blob", "longblob", "mediumblob", "tinyblob", "varbinary",
		// a spatial value, in the binary form that MySQL keeps it in
		"geometry", "point", "linestring", "polygon", "multipoint", "multilinestring",
		"multipolygon", "geometrycollection", "geomcollection",
		// a vector, as the bytes of its float32 values
		"vector":
		goType, zero = "[]byte", "nil"
	case "json":
		goType, zero = "json.RawMessage", "nil"
		if d.Nullable {
			// database/sql scans NULL into a []byte, but not into a type
			// named for one
			goType, zero = "sql.Null[json.RawMessage]", "sql.Null[json.RawMessage]{}"
		}
	case "timestamp", "datetime", "date":
		goType, zero = "time.Time", "time.Time{}"
		if d.Nullable {
			goType, zero = "sql.NullTime", "sql.NullTime{}"
		}
	case "time":
		// time is not supported by the MySQL driver. Can parse the string to time.Time in the user code.
		goType, zero = "string", `""`
		if d.Nullable {
			goType, zero = "sql.NullString", "sql.NullString{}"
		}
	default:
		goType, zero = schemaType(d.Type, d.Nullable, schema)
	}
	// force []byte for SET('a',...)
	if setRE.MatchString(d.Type) {
		goType, zero = "[]byte", "nil"
	}
	// if unsigned ...
	if intRE.MatchString(goType) && d.Unsigned {
		if goType == itype {
			goType, zero = utype, "0"
		} else {
			goType = "u" + goType
		}
	}
	return goType, zero, nil
}

// setRE is the regexp that matches MySQL SET() type definitions.
var setRE = regexp.MustCompile(`(?i)^set\([^)]*\)$`)
