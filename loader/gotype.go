package loader

import (
	"context"
	"regexp"
	"strings"

	"github.com/xo/ox/strcase"

	"github.com/xo/dbtpl/dialect"
	xo "github.com/xo/dbtpl/types"
)

// GoTypeFunc maps a database type to a Go type and its zero value. schema is
// the schema of the generated code, and itype and utype are the Go types of a
// plain integer and of an unsigned one.
type GoTypeFunc func(d xo.Type, schema, itype, utype string) (string, string, error)

// GoTypeFor returns the type mapping of the dialect of the context. A type
// that only the driver scans, as the profile lists it, maps to the Go type of
// the driver. The key [] of the profile is any array.
func GoTypeFor(ctx context.Context) (GoTypeFunc, error) {
	p := Profile(ctx)
	f := familyGoType(p.Family)
	if len(p.Types) == 0 {
		return f, nil
	}
	return func(d xo.Type, schema, itype, utype string) (string, string, error) {
		if t, ok := p.Types["[]"]; ok && d.IsArray {
			return t.Go, t.Zero, nil
		}
		if t, ok := p.Types[baseType(d.Type)]; ok && !d.IsArray {
			if d.Nullable {
				return t.Null, t.Null + "{}", nil
			}
			return t.Go, t.Zero, nil
		}
		return f(d, schema, itype, utype)
	}, nil
}

// familyGoType returns the type mapping of a family.
func familyGoType(family dialect.Family) GoTypeFunc {
	switch family {
	case dialect.Postgres:
		return PostgresGoType
	case dialect.MySQL:
		return MysqlGoType
	case dialect.SQLite3:
		return Sqlite3GoType
	case dialect.SQLServer:
		return SqlserverGoType
	case dialect.Oracle:
		return OracleGoType
	}
	return GenericGoType
}

// baseType returns the name of a type in lower case, with no length or
// precision, such as decimal for DECIMAL(19,4).
func baseType(typ string) string {
	typ = strings.ToLower(typ)
	// a length can come in the middle, as in timestamp(6) with time zone
	for {
		i, j := strings.IndexByte(typ, '('), strings.IndexByte(typ, ')')
		if i == -1 || j < i {
			break
		}
		typ = typ[:i] + " " + typ[j+1:]
	}
	return strings.Join(strings.Fields(typ), " ")
}

// GenericGoType maps a type by its standard SQL name, for a database with no
// mapping of its own. It reads the names that several products use for the
// same type, such as Int64 and BIGINT, and it unwraps Nullable(T) and
// LowCardinality(T). A type it does not know maps to a named type in the
// schema, as the other mappings do, so that a person sees it in the output.
func GenericGoType(d xo.Type, schema, itype, utype string) (string, string, error) {
	typ := strings.ToLower(strings.TrimSpace(d.Type))
	// unwrap the wrappers that ClickHouse writes
	for {
		switch {
		case strings.HasPrefix(typ, "nullable(") && strings.HasSuffix(typ, ")"):
			typ, d.Nullable = typ[len("nullable("):len(typ)-1], true
			continue
		case strings.HasPrefix(typ, "lowcardinality(") && strings.HasSuffix(typ, ")"):
			typ = typ[len("lowcardinality(") : len(typ)-1]
			continue
		}
		break
	}
	// a length or a precision left inside the name, such as STRING(MAX)
	if i := strings.IndexByte(typ, '('); i != -1 && !strings.HasPrefix(typ, "array") {
		typ = strings.TrimSpace(typ[:i])
	}
	nullable := d.Nullable && !d.IsArray
	var goType, zero, null string
	switch {
	case d.IsArray, strings.HasPrefix(typ, "array"), strings.HasPrefix(typ, "list"):
		return "[]byte", "nil", nil
	case typ == "bool", typ == "boolean", typ == "bit":
		goType, zero, null = "bool", "false", "sql.NullBool"
	case typ == "tinyint", typ == "int8", typ == "byteint":
		goType, zero, null = "int8", "0", "sql.NullInt16"
	case typ == "smallint", typ == "int16", typ == "int2", typ == "short":
		goType, zero, null = "int16", "0", "sql.NullInt16"
	case typ == "int", typ == "integer", typ == "int32", typ == "int4", typ == "mediumint", typ == "signed":
		goType, zero, null = itype, "0", "sql.NullInt64"
	case typ == "bigint", typ == "int64", typ == "long", typ == "hugeint", typ == "int128", typ == "int256":
		goType, zero, null = "int64", "0", "sql.NullInt64"
	case typ == "uint8", typ == "utinyint":
		goType, zero, null = "uint8", "0", "sql.NullInt16"
	case typ == "uint16", typ == "usmallint":
		goType, zero, null = "uint16", "0", "sql.NullInt32"
	case typ == "uint32", typ == "uinteger":
		goType, zero, null = utype, "0", "sql.NullInt64"
	case typ == "uint64", typ == "ubigint":
		goType, zero, null = "uint64", "0", "sql.NullInt64"
	case typ == "real", typ == "float4", typ == "float32", typ == "smallfloat":
		goType, zero, null = "float32", "0.0", "sql.NullFloat64"
	case typ == "float", typ == "float8", typ == "float64", typ == "double", typ == "double precision",
		typ == "decimal", typ == "numeric", typ == "number", typ == "dec", typ == "bignumeric",
		typ == "money", typ == "smalldecimal":
		goType, zero, null = "float64", "0.0", "sql.NullFloat64"
	case typ == "blob sub_type 1", typ == "blob sub_type text":
		// the text blob of Firebird
		goType, zero, null = "string", `""`, "sql.NullString"
	case strings.HasPrefix(typ, "blob sub_type "):
		// any other blob of Firebird holds bytes
		return "[]byte", "nil", nil
	case typ == "char", typ == "character", typ == "varchar", typ == "character varying", typ == "nchar",
		typ == "nvarchar", typ == "varchar2", typ == "nvarchar2", typ == "text", typ == "string", typ == "clob",
		typ == "nclob", typ == "shorttext", typ == "alphanum", typ == "fixedstring", typ == "enum", typ == "enum8",
		typ == "enum16", typ == "inet", typ == "ipv4", typ == "ipv6", typ == "interval", typ == "tinytext",
		typ == "mediumtext", typ == "longtext", typ == "symbol", typ == "long varchar", typ == "bpchar":
		goType, zero, null = "string", `""`, "sql.NullString"
	case typ == "date", typ == "date32", typ == "datetime", typ == "datetime64", typ == "timestamp",
		typ == "timestamptz", typ == "time", typ == "timetz", typ == "seconddate",
		typ == "timestamp with time zone", typ == "timestamp without time zone",
		typ == "timestamp with local time zone", typ == "time with time zone", typ == "time without time zone",
		strings.HasPrefix(typ, "timestamp_"), strings.HasPrefix(typ, "timestamp "), strings.HasPrefix(typ, "datetime64"):
		goType, zero, null = "time.Time", "time.Time{}", "sql.NullTime"
	case typ == "uuid", typ == "uniqueidentifier":
		goType, zero, null = "string", `""`, "sql.NullString"
	case typ == "any", typ == "":
		// a value of any type, as a DuckDB macro takes and returns, or a column
		// whose type the catalog does not give, as in Azure Cosmos DB
		return "any", "nil", nil
	case typ == "json", typ == "jsonb", typ == "variant", typ == "object", typ == "map", typ == "struct",
		typ == "super", strings.HasPrefix(typ, "map"), strings.HasPrefix(typ, "struct"), strings.HasPrefix(typ, "tuple"):
		return "json.RawMessage", "nil", nil
	case typ == "blob", typ == "bytea", typ == "bytes", typ == "binary", typ == "varbinary", typ == "raw",
		typ == "long raw", typ == "image", typ == "geometry", typ == "geography", typ == "bitmap",
		typ == "binary varying", typ == "long varbinary", typ == "longblob", typ == "mediumblob", typ == "tinyblob":
		return "[]byte", "nil", nil
	default:
		goType, zero = schemaType(typ, nullable, schema)
		return goType, zero, nil
	}
	if intRE.MatchString(goType) && d.Unsigned {
		if goType == itype {
			goType = utype
		} else {
			goType = "u" + goType
		}
	}
	if nullable {
		return null, null + "{}", nil
	}
	return goType, zero, nil
}

// schemaType returns Go type and zero for a type, removing a "<schema>."
// prefix when the type is determined to be in the same package.
func schemaType(typ string, nullable bool, schema string) (string, string) {
	if strings.HasPrefix(typ, schema+".") {
		// in the same schema, so chop off
		typ = typ[len(schema)+1:]
	}
	if nullable {
		typ = "null_" + typ
	}
	s := strcase.SnakeToCamelIdentifier(typ)
	return s, s + "{}"
}

// intRE matches Go int types.
var intRE = regexp.MustCompile(`^int(8|16|32|64)?$`)
