// Command dbtpl generates Go code, SQL and diagrams from a database schema or
// from a query. It reads the schema through dbmeta, so it works with every
// database that dbmeta and dburl know. See the README for the list.
//
//go:debug x509negativeserial=1
package main

//go:generate go generate ./internal/drivers
//go:generate go run gen.go
//go:generate go generate ./internal

import (
	"context"

	"github.com/xo/dbtpl/cmd"
	_ "github.com/xo/dbtpl/internal/drivers" // the drivers and the dbmeta models
)

// name and version are the name and the version of the command. build.sh
// sets them. When version is empty, ox takes the version from the build
// info.
var (
	name    = "dbtpl"
	version = ""
)

func main() {
	cmd.Run(context.Background(), name, version)
}
