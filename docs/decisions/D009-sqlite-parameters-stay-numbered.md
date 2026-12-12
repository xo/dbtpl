# D009. SQLite parameters stay numbered

Status: Decided.

dbmeta gives `?` as the parameter of SQLite. dbtpl wrote `$1`, `$2` and so on,
and SQLite reads both. The maintainers decided on 2026-12-12 to keep `$1`, so
that the code that dbtpl generates for SQLite does not change. The profile
sets `Numbered`, and `Profile.Placeholder` writes the parameter.

libSQL and rqlite share the profile. Neither was run with it, so both are
provisional (D003).
