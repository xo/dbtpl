package loader

import (
	"regexp"

	xo "github.com/xo/dbtpl/types"
)

// OracleGoType parse a oracle type into a Go type based on the column
// definition.
func OracleGoType(d xo.Type, schema, itype, utype string) (string, string, error) {
	var goType, zero string
	// strip remaining length (on things like timestamp)
	switch orLenRE.ReplaceAllString(d.Type, "") {
	case "char", "nchar", "varchar", "varchar2", "nvarchar2", "clob", "nclob", "rowid", "urowid",
		// a JSON value and an XML value, which the driver gives as their
		// text, and which Oracle takes from text and not from RAW
		"json", "xmltype":
		goType, zero = "string", `""`
		if d.Nullable {
			goType, zero = "sql.NullString", "sql.NullString{}"
		}
	case "interval day to second":
		goType, zero = "time.Duration", "0"
		if d.Nullable {
			goType, zero = "sql.Null[time.Duration]", "sql.Null[time.Duration]{}"
		}
	case "interval year to month", "vector":
		// The driver gives its own type for an interval, and a slice whose
		// type follows the format of a vector, which the type name does not
		// give. It takes the same value back.
		goType, zero = "any", "nil"
	case "boolean":
		goType, zero = "bool", "false"
		if d.Nullable {
			goType, zero = "sql.NullBool", "sql.NullBool{}"
		}
	case "number":
		switch {
		case d.Prec == 0 && d.Scale == 0 && !d.Nullable:
			goType, zero = "int", "0"
		case d.Scale != 0 && !d.Nullable:
			goType, zero = "float64", "0.0"
		case d.Scale != 0 && d.Nullable:
			goType, zero = "sql.NullFloat64", "sql.NullFloat64{}"
		case !d.Nullable:
			goType, zero = "int64", "0"
		default:
			goType, zero = "sql.NullInt64", "sql.NullInt64{}"
		}
	case "integer", "int", "smallint":
		// a column of a table is NUMBER(38), but the attribute of an object
		// type, which a table function returns, keeps the name it was
		// declared with
		goType, zero = "int64", "0"
		if d.Nullable {
			goType, zero = "sql.NullInt64", "sql.NullInt64{}"
		}
	case "binary_float":
		goType, zero = "float32", "0.0"
		if d.Nullable {
			goType, zero = "sql.NullFloat64", "sql.NullFloat64{}"
		}
	case "float", "binary_double":
		goType, zero = "float64", "0.0"
		if d.Nullable {
			goType, zero = "sql.NullFloat64", "sql.NullFloat64{}"
		}
	case "date", "timestamp", "timestamp with time zone", "timestamp with local time zone":
		goType, zero = "time.Time", "time.Time{}"
		if d.Nullable {
			goType, zero = "sql.NullTime", "sql.NullTime{}"
		}
	case "blob", "long raw", "raw":
		goType, zero = "[]byte", "nil"
	default:
		goType, zero = schemaType(d.Type, d.Nullable, schema)
	}
	// handle bools
	switch {
	case goType == "int64" && d.Prec == 1 && !d.Nullable:
		goType, zero = "bool", "false"
	case goType == "sql.NullInt64" && d.Prec == 1 && d.Nullable:
		goType, zero = "sql.NullBool", "sql.NullBool{}"
	}
	return goType, zero, nil
}

// orLenRE is a regexp that matches lengths.
var orLenRE = regexp.MustCompile(`\([^)]*\)`)
