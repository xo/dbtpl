# D007. The prose test covers the files rewritten for the move

Status: Decided.

`TestProseIsSimpleEnglish` checks the rules of the `simple-english` skill that
a machine can check, as dbmeta does. dbmeta checks every file. dbtpl has a
long history of comments and templates written before the skill, and a test
over all of them fails on several hundred lines that nobody changed.

The maintainers decided on 2026-12-12 that the test reads the files that were
written or rewritten for the move to dbmeta: the documents in the root and in
`docs/`, and the Go files of `dialect`, `internal/drivers` and `loader`. The
list is `proseRoots` in `prose_test.go`. A package joins the list when it is
rewritten, and the list only grows.
