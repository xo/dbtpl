#!/bin/bash

set -ex

YAEGI="go run github.com/traefik/yaegi/cmd/yaegi@v0.16.3"

$YAEGI extract github.com/xo/dbtpl/loader
$YAEGI extract github.com/xo/dbtpl/dialect
$YAEGI extract github.com/xo/dbtpl/types
$YAEGI extract os/exec
$YAEGI extract github.com/kenshaw/glob
$YAEGI extract github.com/goccy/go-yaml
$YAEGI extract github.com/xo/ox/strcase
$YAEGI extract github.com/Masterminds/sprig/v3
$YAEGI extract github.com/yookoala/realpath
$YAEGI extract golang.org/x/tools/imports
$YAEGI extract mvdan.cc/gofumpt/format
perl -pi -e 's/.*\n// if /Custom/' github_com-goccy-go-yaml.go
