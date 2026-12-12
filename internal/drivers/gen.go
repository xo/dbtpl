//go:build ignore

// Command gen writes one file for each database driver that dbtpl links. Each
// file imports the Go driver that dburl names for the scheme and the dbmeta
// model of its dialect, under a build constraint that a build can turn off.
//
// Run it with go generate in this directory.
package main

import (
	"bytes"
	"cmp"
	"fmt"
	"go/format"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xo/dbmeta"
	"github.com/xo/dburl"

	"github.com/xo/dbtpl/dialect"
)

// driver is one driver that dbtpl links.
type driver struct {
	// Tag is the build tag, which is the dburl scheme.
	Tag string
	// Name is the name of the product.
	Name string
	// Pkg is the Go driver, which is Scheme.GoPackage in dburl.
	Pkg string
	// Model is the dbmeta model, under github.com/xo/dbmeta/models.
	Model string
	// OptIn says that a build links the driver only when it names the tag,
	// as usql does for the same driver.
	OptIn bool
}

// drivers are the drivers that dbtpl links. The list is every dburl scheme
// whose dialect has a dbmeta model. See docs/DATABASES.md.
var drivers = []driver{
	{"pgx", "PostgreSQL", "github.com/jackc/pgx/v5/stdlib", "postgres", false},
	{"cockroachdb", "CockroachDB", "github.com/jackc/pgx/v5/stdlib", "cockroachdb", false},
	{"redshift", "Amazon Redshift", "github.com/jackc/pgx/v5/stdlib", "redshift", false},
	{"cratedb", "CrateDB", "github.com/jackc/pgx/v5/stdlib", "cratedb", false},
	{"questdb", "QuestDB", "github.com/jackc/pgx/v5/stdlib", "questdb", false},
	{"mysql", "MySQL and MariaDB", "github.com/go-sql-driver/mysql", "mysql", false},
	{"tidb", "TiDB", "github.com/go-sql-driver/mysql", "tidb", false},
	{"vitess", "Vitess", "github.com/go-sql-driver/mysql", "vitess", false},
	{"memsql", "SingleStore", "github.com/go-sql-driver/mysql", "singlestore", false},
	{"moderncsqlite", "SQLite3", "modernc.org/sqlite", "sqlite3", false},
	{"libsql", "libSQL", "github.com/xo/dbimp/libsql", "libsql", false},
	{"rqlite", "rqlite", "github.com/xo/dbimp/rqlite", "rqlite", false},
	{"sqlserver", "Microsoft SQL Server", "github.com/microsoft/go-mssqldb", "sqlserver", false},
	{"oracle", "Oracle Database", "github.com/xo/oracle", "oracle", false},
	{"duckdb", "DuckDB", "github.com/duckdb/duckdb-go/v2", "duckdb", false},
	{"clickhouse", "ClickHouse", "github.com/xo/dbimp/clickhouse", "clickhouse", false},
	{"snowflake", "Snowflake", "github.com/xo/dbimp/snowflake", "snowflake", false},
	{"bigquery", "Google BigQuery", "github.com/xo/dbimp/bigquery", "bigquery", false},
	{"spanner", "Google Cloud Spanner", "github.com/xo/dbimp/spanner", "spanner", false},
	{"databricks", "Databricks", "github.com/xo/dbimp/databricks", "databricks", false},
	{"trino", "Trino", "github.com/xo/dbimp/trino", "trino", false},
	{"presto", "Presto", "github.com/xo/dbimp/trino", "presto", false},
	{"firebirdsql", "Firebird", "github.com/nakagami/firebirdsql", "firebird", false},
	{"vertica", "Vertica", "github.com/vertica/vertica-sql-go", "vertica", false},
	{"exasol", "Exasol", "github.com/xo/dbimp/exasol", "exasol", false},
	{"hive", "Apache Hive", "github.com/xo/dbimp/hive", "hive", false},
	{"impala", "Apache Impala", "github.com/xo/dbimp/hive", "impala", false},
	{"avatica", "Apache Avatica", "github.com/xo/dbimp/avatica", "avatica", false},
	{"athena", "Amazon Athena", "github.com/xo/dbimp/athena", "athena", false},
	{"maxcompute", "Alibaba MaxCompute", "github.com/xo/dbimp/maxcompute", "maxcompute", false},
	{"tablestore", "Alibaba Tablestore", "github.com/xo/dbimp/tablestore", "tablestore", false},
	{"databend", "Databend", "github.com/xo/dbimp/databend", "databend", false},
	{"cassandra", "Apache Cassandra and ScyllaDB", "github.com/xo/cassandra", "cassandra", false},
	{"arangodb", "ArangoDB", "github.com/xo/dbimp/arangodb", "arangodb", false},
	{"couchbase", "Couchbase", "github.com/xo/dbimp/couchbase", "couchbase", false},
	{"cosmos", "Azure Cosmos DB", "github.com/xo/dbimp/cosmos", "cosmos", false},
	{"drill", "Apache Drill", "github.com/xo/dbimp/drill", "drill", false},
	{"druid", "Apache Druid", "github.com/xo/dbimp/druid", "druid", false},
	{"elasticsearch", "Elasticsearch", "github.com/xo/dbimp/elasticsearch", "elasticsearch", false},
	{"opensearch", "OpenSearch", "github.com/xo/dbimp/opensearch", "opensearch", false},
	{"solr", "Apache Solr", "github.com/xo/dbimp/solr", "solr", false},
	{"influxdb", "InfluxDB 3", "github.com/xo/dbimp/influxdb", "influxdb", false},
	{"influxql", "InfluxDB (InfluxQL)", "github.com/xo/dbimp/influxdb", "influxql", false},
	{"neo4j", "Neo4j", "github.com/xo/dbimp/neo4j", "neo4j", false},
	{"surrealdb", "SurrealDB", "github.com/xo/dbimp/surrealdb", "surrealdb", false},
	{"hdb", "SAP HANA", "github.com/SAP/go-hdb/driver", "hana", true},
	{"ydb", "YDB", "github.com/ydb-platform/ydb-go-sdk/v3", "ydb", true},
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// unsupported holds, for the tag of a driver, the platforms that the driver
// does not build on. DuckDB has no library for 32 bit arm on Linux, as usql
// also finds.
var unsupported = map[string]string{
	"duckdb": "!(linux && arm)",
}

// run writes the files.
func run() error {
	slices.SortFunc(drivers, func(a, b driver) int { return cmp.Compare(a.Tag, b.Tag) })
	for _, d := range drivers {
		constraint := fmt.Sprintf("(!no_drivers || %[1]s) && !no_%[1]s", d.Tag)
		if d.OptIn {
			constraint = fmt.Sprintf("%[1]s && !no_%[1]s", d.Tag)
		}
		if s, ok := unsupported[d.Tag]; ok {
			constraint += " && " + s
		}
		buf := new(bytes.Buffer)
		fmt.Fprintf(buf, "//go:build %s\n\n", constraint)
		fmt.Fprintf(buf, "package drivers\n\n// Code generated by gen.go. DO NOT EDIT.\n\n")
		fmt.Fprintf(buf, "import (\n\t_ %q // the %s driver\n\t_ %q // the dbmeta model\n)\n",
			d.Pkg, d.Name, "github.com/xo/dbmeta/models/"+d.Model)
		b, err := format.Source(buf.Bytes())
		if err != nil {
			return fmt.Errorf("formatting %s: %w", d.Tag, err)
		}
		if err := os.WriteFile(d.Tag+".go", b, 0o644); err != nil {
			return fmt.Errorf("writing %s: %w", d.Tag, err)
		}
	}
	// the list of drivers, for the documentation and the tests
	buf := new(bytes.Buffer)
	buf.WriteString("package drivers\n\n// Code generated by gen.go. DO NOT EDIT.\n\n")
	buf.WriteString("// Driver is one driver that dbtpl can link.\ntype Driver struct {\n")
	buf.WriteString("\t// Tag is the build tag, which is the dburl scheme.\n\tTag string\n")
	buf.WriteString("\t// Name is the name of the product.\n\tName string\n")
	buf.WriteString("\t// Pkg is the Go driver.\n\tPkg string\n")
	buf.WriteString("\t// Model is the dbmeta model.\n\tModel string\n")
	buf.WriteString("\t// OptIn says that a build links the driver only when it names the tag.\n\tOptIn bool\n}\n\n")
	buf.WriteString("// All returns every driver that dbtpl can link, whether or not this build\n// links it.\nfunc All() []Driver {\n\treturn []Driver{\n")
	for _, d := range drivers {
		fmt.Fprintf(buf, "\t\t{%q, %q, %q, %q, %v},\n", d.Tag, d.Name, d.Pkg, strings.TrimSpace(d.Model), d.OptIn)
	}
	buf.WriteString("\t}\n}\n")
	b, err := format.Source(buf.Bytes())
	if err != nil {
		return fmt.Errorf("formatting the list: %w", err)
	}
	if err := os.WriteFile("list.go", b, 0o644); err != nil {
		return fmt.Errorf("writing the list: %w", err)
	}
	return writeDoc(filepath.Join("..", "..", "docs", "DATABASES.md"))
}

// writeDoc writes the table of databases between the markers of the document
// at path.
func writeDoc(path string) error {
	dialects := make(map[string]string)
	for _, s := range dburl.BaseSchemes() {
		dialects[s.Name] = s.Dialect
	}
	buf := new(bytes.Buffer)
	buf.WriteString("| Database | Scheme | Dialect | Tier | Insert | Upsert | Go driver | Build |\n")
	buf.WriteString("| --- | --- | --- | --- | --- | --- | --- | --- |\n")
	for _, d := range drivers {
		name, ok := dialects[d.Tag]
		if !ok {
			return fmt.Errorf("dburl has no scheme %q", d.Tag)
		}
		p := dialect.For(dbmeta.Dialect(name))
		build := "default"
		if d.OptIn {
			build = "`-tags " + d.Tag + "`"
		}
		fmt.Fprintf(buf, "| %s | `%s` | `%s` | %s | %s | %s | `%s` | %s |\n",
			d.Name, d.Tag, name, p.Tier, orNone(string(p.Insert)), orNone(string(p.Upsert)), d.Pkg, build)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	const begin, end = "<!-- DATABASES BEGIN -->\n", "<!-- DATABASES END -->"
	i, j := bytes.Index(body, []byte(begin)), bytes.Index(body, []byte(end))
	if i == -1 || j < i {
		return fmt.Errorf("%s has no %q and %q markers", path, strings.TrimSpace(begin), end)
	}
	out := append(append(append([]byte{}, body[:i+len(begin)]...), buf.Bytes()...), body[j:]...)
	return os.WriteFile(path, out, 0o644)
}

// orNone writes an empty mode as none.
func orNone(s string) string {
	if s == "" {
		return "none"
	}
	return "`" + s + "`"
}
