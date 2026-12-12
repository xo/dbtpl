package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"reflect"
	"strings"
	"time"
)

// roundTrip reads every row of a table into the generated type T, inserts
// each row again from the fields of T, and checks that each row then appears
// twice. It shows that each Go type of T both reads and writes its column.
//
// The fields of T follow the columns of the table in order, as SELECT * gives
// them. placeholder gives the parameter for the column at the index, from 1.
// The options say which columns the database sets itself.
func roundTrip[T any](ctx context.Context, db *sql.DB, table string, placeholder func(int) string, opts ...tripOption) error {
	var skip []string
	for _, o := range opts {
		skip = append(skip, o.skip...)
	}
	before, cols, err := readAll[T](ctx, db, table)
	if err != nil {
		return err
	}
	if len(before) == 0 {
		return fmt.Errorf("%s has no rows", table)
	}
	keep := make([]int, 0, len(cols))
	for i, col := range cols {
		if !hasFold(skip, col) {
			keep = append(keep, i)
		}
	}
	// insert each row again
	names, params := make([]string, len(keep)), make([]string, len(keep))
	for i, j := range keep {
		names[i], params[i] = cols[j], placeholder(i+1)
	}
	sqlstr := "INSERT INTO " + table + " (" + strings.Join(names, ", ") + ") VALUES (" + strings.Join(params, ", ") + ")"
	for n, row := range before {
		v := reflect.ValueOf(row).Elem()
		args := make([]any, len(keep))
		for i, j := range keep {
			args[i] = v.Field(j).Interface()
		}
		if _, err := db.ExecContext(ctx, sqlstr, args...); err != nil {
			return fmt.Errorf("insert row %d into %s: %w", n+1, table, err)
		}
	}
	after, _, err := readAll[T](ctx, db, table)
	if err != nil {
		return err
	}
	for n, row := range before {
		count := 0
		for _, other := range after {
			if equal(row, other, keep) {
				count++
			}
		}
		if count != 2 {
			return fmt.Errorf("row %d of %s was read back %d times, want 2; the closest row differs in %s",
				n+1, table, count, closest(row, after, keep, cols))
		}
	}
	fmt.Printf("%s: %d rows of %d columns read, written and read again\n", table, len(before), len(keep))
	return nil
}

// tripOption is an option of roundTrip.
type tripOption struct {
	skip []string
}

// skipCols names columns that the database sets itself. A round trip reads
// them, but does not write or compare them.
func skipCols(cols ...string) tripOption {
	return tripOption{skip: cols}
}

// readAll reads every row of a table, with each column scanned into the
// field of T at the same index.
func readAll[T any](ctx context.Context, db *sql.DB, table string) ([]*T, []string, error) {
	rows, err := db.QueryContext(ctx, "SELECT * FROM "+table)
	if err != nil {
		return nil, nil, fmt.Errorf("select from %s: %w", table, err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, nil, err
	}
	if n := reflect.TypeFor[T]().NumField(); n != len(cols) {
		return nil, nil, fmt.Errorf("%s has %d columns and its type has %d fields", table, len(cols), n)
	}
	var res []*T
	for rows.Next() {
		row := new(T)
		v := reflect.ValueOf(row).Elem()
		dest := make([]any, len(cols))
		for i := range dest {
			dest[i] = v.Field(i).Addr().Interface()
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, nil, fmt.Errorf("scan %s: %w", table, err)
		}
		res = append(res, row)
	}
	return res, cols, rows.Err()
}

// equal reports whether two rows hold the same value in each field at the
// indexes. A field is compared by the value it gives the driver, and a time
// by its instant, because a driver can read the same instant back in another
// time zone.
func equal[T any](a, b *T, fields []int) bool {
	va, vb := reflect.ValueOf(a).Elem(), reflect.ValueOf(b).Elem()
	for _, i := range fields {
		x, y := driverValue(va.Field(i).Interface()), driverValue(vb.Field(i).Interface())
		if tx, ok := x.(time.Time); ok {
			if ty, ok := y.(time.Time); !ok || !tx.Equal(ty) {
				return false
			}
			continue
		}
		if !reflect.DeepEqual(x, y) {
			return false
		}
	}
	return true
}

// closest describes the fields that differ between a row and the row of
// others that differs from it in the fewest fields.
func closest[T any](row *T, others []*T, fields []int, cols []string) string {
	var best []string
	for _, other := range others {
		var diff []string
		va, vb := reflect.ValueOf(row).Elem(), reflect.ValueOf(other).Elem()
		for _, i := range fields {
			if !equal(row, other, []int{i}) {
				diff = append(diff, fmt.Sprintf("%s (%#v, read back %#v)", cols[i], va.Field(i).Interface(), vb.Field(i).Interface()))
			}
		}
		if len(diff) != 0 && (best == nil || len(diff) < len(best)) {
			best = diff
		}
	}
	return strings.Join(best, ", ")
}

// driverValue is the value that a field gives the driver, or the field when
// it gives none.
func driverValue(v any) any {
	// a nil pointer is NULL, as database/sql takes it
	if rv := reflect.ValueOf(v); rv.Kind() == reflect.Pointer && rv.IsNil() {
		return nil
	}
	if d, ok := v.(driver.Valuer); ok {
		if x, err := d.Value(); err == nil {
			return x
		}
	}
	return v
}

// hasFold reports whether a name is in a list, with case ignored.
func hasFold(list []string, name string) bool {
	for _, s := range list {
		if strings.EqualFold(s, name) {
			return true
		}
	}
	return false
}

// dollar is a PostgreSQL parameter.
func dollar(i int) string { return fmt.Sprintf("$%d", i) }

// question is a MySQL and SQLite parameter.
func question(int) string { return "?" }

// atP is a SQL Server parameter.
func atP(i int) string { return fmt.Sprintf("@p%d", i) }

// colon is an Oracle parameter.
func colon(i int) string { return fmt.Sprintf(":%d", i) }
