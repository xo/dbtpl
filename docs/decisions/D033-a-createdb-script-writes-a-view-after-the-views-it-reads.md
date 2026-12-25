# D033. A createdb script writes a view after the views it reads

Status: Decided.

The maintainers decided on 2026-12-25 to correct the order of the views. The
script wrote them by name. In northwind, `category_sales_for_1997` came before
`product_sales_for_1997`, which it reads, and the database refused it.

## How the template finds what a view reads

The template looks for the names of the other views in the definition of each
view. It does not ask the catalog, because dbtpl reads no list of what a view
reads, and not every database has one.

The search leaves out strings, comments and a name after `AS`, which is an
alias. It reads a quoted name as one name, and it does not compare the case of
the letters. A column with the name of a view counts as that view. That changes
the order, and in most scripts it does no harm. If two views then seem to read
each other, one of them can come too early.

A view that reads no other view keeps its place, so a script changes only
where it must.

`TestSortViews` checks the search and the order. `TestCreatedbDuckDB` runs a
script on DuckDB in which a view reads one that comes after it by name.
