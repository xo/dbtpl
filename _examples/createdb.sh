#!/bin/bash

# createdb.sh makes the user and database of an example on each server, as
# the administrator that dbrun gives. It drops them first when they exist.

SRC=$(realpath $(cd -P "$(dirname "${BASH_SOURCE[0]}")" && pwd))

source $SRC/dbrun.sh

DATABASES="mysql oracle postgres sqlite3 sqlserver"
NAME=
PASS=

OPTIND=1
while getopts "d:n:p:" opt; do
case "$opt" in
  d) DATABASES=$OPTARG ;;
  n) NAME=$OPTARG ;;
  p) PASS=$OPTARG ;;
esac
done

if [ -z "$NAME" ]; then
  echo "usage: $0 [-d DATABASES] [-p PASS] -n <NAME>"
  exit 1
fi

if [ -z "$PASS" ]; then
  PASS="$NAME"
fi

pushd $SRC &> /dev/null
for TYPE in $DATABASES; do
  if [ "$TYPE" = "sqlite3" ]; then
    if [ -e "$NAME.db" ]; then
      (set -x;
        rm "$NAME.db"
      )
    fi
    continue
  fi
  DB=$(admin_url $TYPE)
  (set -x;
    usql $DB \
      --set=DB="$DB" \
      --set=NAME="$NAME" \
      --set=PASS="$PASS" \
      -c "\\echo 'DB:       ':'DB'" \
      -c "\\echo 'NAME:     ':'NAME'" \
      -c "\\echo 'PASS:     ':'PASS'" \
      -f $SRC/init/$TYPE.sql
  )
done
popd &> /dev/null
