# D027. A Mermaid template draws the schema for zuzu

Status: Decided.

The maintainers decided on 2026-12-12 that dbtpl ships a template, named
`mermaid`, that writes the schema as an `erDiagram` of Mermaid. The file is
`dbtpl.dbtpl.mmd`. The renderer that the template is written for is
[zuzu](https://github.com/xo/zuzu), and the zuzu project gave the rules
below. Mermaid.js also reads the file.

## The front matter

The front matter holds the `title`, which is the name of the schema. Its
`config` holds `zuzu.pack: true`, which puts the tables with no relationship
in a grid. The flag `--mermaid-layout` adds `layout`. The template sets no
`theme` and no `look`, because the viewer chooses them. It writes no
section `er` of the config, because zuzu reads each key there as an issue.
The direction is a line of the body, `direction LR`.

## The entities and the attributes

Each table is an entity with an id and a label, as
`public_orders["public.orders"]`. The id is the name of the table with its
schema, and each character that is not a letter, a digit, `_` or `-`
becomes `_`. Mermaid has no escape for a double quote in a label, so it
becomes a single quote.

An attribute is a type, a name, its keys and a comment:

1. The type and the name must each be one word. A space becomes `_`, as in
   `character_varying(40)`.
2. A comma becomes `_` too, as in `numeric(10_2)`, because Mermaid.js reads
   a comma as the comma between two keys. The comment then holds the type,
   `numeric(10,2)`.
3. A name that changes, such as `1x`, becomes `_1x`, and the comment holds
   the name.
4. The keys are `PK`, `FK` and `UK`. `UK` marks a column that a unique index
   holds alone.

A view draws with a dashed border, through `classDef view`.

## The relationships

Each foreign key is one relationship, from the table it refers to, to the
table that has it. A foreign key on more than one column is one
relationship too. The label is the columns of the key, as `"customer_id"`
or `"(order_id, line_no)"`. The flag `--mermaid-edge-label` changes it to
the name of the key, or to none.

| Part | When | Written |
| --- | --- | --- |
| the end at the referred table | each column is not null | `\|\|` |
| the end at the referred table | a column is nullable | `\|o` |
| the end at the table | the columns are the primary key or a unique index | `o\|` |
| the end at the table | otherwise | `o{` |
| the line | each column is part of the primary key | `--`, solid |
| the line | otherwise | `..`, dashed |

The end at the table is never one or more, because a schema cannot say that
a row has at least one child.

## Tests

`TestGenerateSQLite` writes the diagram of its schema and checks the front
matter, an entity, the keys, a changed name, and each kind of relationship.
The examples write the diagram next to the Graphviz file.

## The dot template

The same change fixed the dot template. The flag `--dot-defaults` is a
string, and the template read it as a list of strings, so it wrote no
defaults. Graphviz then drew each table inside an ellipse, its default shape.
The template now reads the string, and `TestGenerateSQLite` checks for
`node [shape=none, margin=0]`.
