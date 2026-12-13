//go:build hdb

package main

import (
	"context"
	"database/sql"
	"fmt"
	"math/big"

	_ "github.com/SAP/go-hdb/driver"

	models "github.com/xo/dbtpl/_examples/chinook/hana"
)

func init() {
	register("hana", models.SetLogger, func(ctx context.Context, db *sql.DB) error {
		// a track, and its album and artist through their foreign keys
		t, err := models.TrackByTrackID(ctx, db, 1)
		if err != nil {
			return err
		}
		a, err := t.Album(ctx, db)
		if err != nil {
			return err
		}
		ar, err := a.Artist(ctx, db)
		if err != nil {
			return err
		}
		fmt.Printf("track %d: %q, on %q by %q\n", t.TrackID, t.Name, a.Title, ar.Name.String)
		// the lines of an invoice, by the index on the invoice
		lines, err := models.Collect(models.InvoiceLineByInvoiceID(ctx, db, 1))
		if err != nil {
			return err
		}
		for _, l := range lines {
			lt, err := l.Track(ctx, db)
			if err != nil {
				return err
			}
			// an hdb.Decimal is a big.Rat
			price := (*big.Rat)(&l.UnitPrice).FloatString(2)
			fmt.Printf("invoice %d: %v of %q at %s\n", l.InvoiceID, l.Quantity, lt.Name, price)
		}
		// an employee reports to another employee
		e, err := models.EmployeeByEmployeeID(ctx, db, 2)
		if err != nil {
			return err
		}
		boss, err := e.Employee(ctx, db)
		if err != nil {
			return err
		}
		fmt.Printf("employee %d: %s %s reports to %s %s\n", e.EmployeeID, e.FirstName, e.LastName, boss.FirstName, boss.LastName)
		// an upsert of a row that exists updates it. No row refers to
		// employee 8, because DuckDB refuses to update a row that another
		// row refers to.
		if e, err = models.EmployeeByEmployeeID(ctx, db, 8); err != nil {
			return err
		}
		name := e.LastName
		e.LastName = name + " (upserted)"
		if err := e.Upsert(ctx, db); err != nil {
			return err
		}
		if e, err = models.EmployeeByEmployeeID(ctx, db, 8); err != nil {
			return err
		}
		fmt.Printf("employee %d after the upsert: %q\n", e.EmployeeID, e.LastName)
		e.LastName = name
		return e.Upsert(ctx, db)
	})
}
