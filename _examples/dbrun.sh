# dbrun.sh gives the URLs of the databases that the examples run against.
# A script sources it. dbrun, which the dbmeta repository builds, starts each
# server and gives its URL, as CONTRIBUTING.md says. DBMETA_OWNER_NAME must
# name the owner of the servers, and dbrun must be on the PATH.

if [ -z "$DBMETA_OWNER_NAME" ]; then
  echo "error: DBMETA_OWNER_NAME is not set" >&2
  exit 1
fi

# admin_url prints the URL of the administrator of the server of a type, as
# dbrun gives it.
admin_url() {
  dbrun dsn $1 | tail -1 | awk '{print $2}'
}

# test_url prints the URL of the user and database that createdb.sh makes for
# an example on the server of a type. The user, its password and its database
# all take the name of the example.
test_url() {
  local typ=$1 name=$2 url hostport
  if [ "$typ" = "sqlite3" ]; then
    # the examples link modernc.org/sqlite, which this scheme names
    echo "moderncsqlite:$name.db"
    return
  fi
  url=$(admin_url $typ)
  hostport=$(echo "$url" | sed -E 's#^[^@]*@([^/?]*).*#\1#')
  case $typ in
    postgres)  echo "postgres://$name:$name@$hostport/$name?sslmode=disable" ;;
    mysql)     echo "mysql://$name:$name@$hostport/$name" ;;
    sqlserver) echo "sqlserver://$name:$name@$hostport?database=$name&encrypt=disable" ;;
    oracle)    echo "oracle://$name:$name@$hostport/$(echo "$url" | sed -E 's#^[^@]*@[^/]*/([^?]*).*#\1#')" ;;
    *)         echo "error: $typ has no URL" >&2; return 1 ;;
  esac
}
