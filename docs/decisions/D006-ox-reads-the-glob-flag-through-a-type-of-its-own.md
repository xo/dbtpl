# D006. ox reads the glob flag through a type of its own

Status: Decided.

ox v0.9.1 removed its glob package and `otx.Any`. The maintainers decided on
2026-12-12 to keep the flags that take a glob and to register the type in
`cmd/cmd.go`, with `ox.RegisterTypeName` and `ox.RegisterTextType`. Template
values use `otx.Value` in place of `otx.Any`.

The flags, their names and the patterns they accept did not change.
