package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	models "github.com/xo/dbtpl/_examples/django/oracle"
)

func runOracle(ctx context.Context, db *sql.DB) error {
	now := time.Now()
	a := &models.Author{
		Name: sql.NullString{String: "author 1", Valid: true},
	}
	if err := a.Insert(ctx, db); err != nil {
		return err
	}
	t := &models.Tag{
		Tag: sql.NullString{String: "tag 1", Valid: true},
	}
	if err := t.Insert(ctx, db); err != nil {
		return err
	}
	b := &models.Book{
		ISBN:              sql.NullString{String: "1", Valid: true},
		BookType:          1,
		Title:             sql.NullString{String: "book 1", Valid: true},
		Year:              int64(now.Year()),
		Available:         now,
		BooksAuthorIDFkey: a.AuthorID,
	}
	if err := b.Insert(ctx, db); err != nil {
		return err
	}
	bt := &models.BooksTag{
		BookID: b.BookID,
		TagID:  t.TagID,
	}
	if err := bt.Insert(ctx, db); err != nil {
		return err
	}
	books, err := models.Collect(models.BooksByBooksAuthorIDFkey(ctx, db, a.AuthorID))
	if err != nil {
		return err
	}
	for _, book := range books {
		fmt.Fprintf(os.Stdout, "book %d: %q (%s) %d\n", book.BookID, book.Title.String, book.ISBN.String, book.Year)
	}
	return nil
}
