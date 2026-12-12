# Backlog

Work that is known and not done. Remove an item when it is done, and record
a decision when the work decided something.

## Asked of dbmeta

dbmeta v0.55.8 gave the columns of a table function on Oracle and SQL
Server, and the reserved words of a product (D029). Two faults are not asked
yet (D029):

- On Firebird, the default of a column starts with the word `DEFAULT`, such
  as `DEFAULT ''`. The createdb template writes `DEFAULT DEFAULT ''`.
- On MySQL, the northwind fixture makes `hr.staff`, which refers to
  `northwind.employees`. A second `dbrun fixture northwind mysql` cannot drop
  `northwind`.
