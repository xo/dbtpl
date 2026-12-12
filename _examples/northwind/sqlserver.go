package main

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/microsoft/go-mssqldb"

	models "github.com/xo/dbtpl/_examples/northwind/sqlserver"
)

func init() {
	register("sqlserver", models.SetLogger, func(ctx context.Context, db *sql.DB) error {
		p, err := models.ProductByProductID(ctx, db, 16)
		if err != nil {
			return err
		}
		fmt.Printf("product %d: %q\n", p.ProductID, p.ProductName)
		// a category has a text LOB and a binary LOB
		c, err := models.CategoryByCategoryID(ctx, db, 1)
		if err != nil {
			return err
		}
		fmt.Printf("category %d: %q, %q, a picture of %d bytes\n", c.CategoryID, c.CategoryName, c.Description.String, len(c.Picture))
		// an upsert of a row that exists updates it
		s, err := models.ShipperByShipperID(ctx, db, 1)
		if err != nil {
			return err
		}
		name := s.CompanyName
		s.CompanyName = name + " (upserted)"
		if err := s.Upsert(ctx, db); err != nil {
			return err
		}
		if s, err = models.ShipperByShipperID(ctx, db, 1); err != nil {
			return err
		}
		fmt.Printf("shipper %d after the upsert: %q\n", s.ShipperID, s.CompanyName)
		s.CompanyName = name
		if err := s.Upsert(ctx, db); err != nil {
			return err
		}
		return nil
	})
}
