//go:build dbtpl

package mermaid

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"text/template"

	"github.com/xo/dbtpl/loader"
	xo "github.com/xo/dbtpl/types"
)

// Init registers the template.
func Init(ctx context.Context, f func(xo.TemplateType)) error {
	f(xo.TemplateType{
		Modes: []string{"schema"},
		Flags: []xo.Flag{
			{
				ContextKey: PackKey,
				Type:       "bool",
				Desc:       "put the tables with no relationship in a grid (zuzu.pack)",
				Default:    true,
			},
			{
				ContextKey: LayoutKey,
				Type:       "string",
				Desc:       "layout of the diagram, such as elk or dagre",
			},
			{
				ContextKey: DirectionKey,
				Type:       "string",
				Desc:       "direction of the diagram",
				Enums:      []string{"LR", "TB", "BT", "RL"},
			},
			{
				ContextKey: EdgeLabelKey,
				Type:       "string",
				Desc:       "relationship label: the foreign key columns, its name, or none",
				Enums:      []string{"columns", "name", "none"},
			},
		},
		Funcs: NewFuncs,
		Process: func(ctx context.Context, _ string, set *xo.Set, emit func(xo.Template)) error {
			if len(set.Schemas) == 0 {
				return errors.New("mermaid template must be passed at least one schema")
			}
			for _, schema := range set.Schemas {
				emit(xo.Template{
					Partial:  "mermaid",
					Dest:     "dbtpl.dbtpl.mmd",
					SortName: schema.Name,
					Data:     schema,
				})
			}
			return nil
		},
	})
	return nil
}

// Funcs is a set of template funcs.
type Funcs struct {
	driver    string
	schema    string
	pack      bool
	layout    string
	direction string
	edgeLabel string
}

// NewFuncs creates a set of template funcs for the context.
func NewFuncs(ctx context.Context, _ string) (template.FuncMap, error) {
	_, _, schema := xo.DriverDbSchema(ctx)
	f := &Funcs{
		driver:    string(loader.Profile(ctx).Family),
		schema:    schema,
		pack:      Pack(ctx),
		layout:    Layout(ctx),
		direction: Direction(ctx),
		edgeLabel: EdgeLabel(ctx),
	}
	return f.FuncMap(), nil
}

// FuncMap returns the func map.
func (f *Funcs) FuncMap() template.FuncMap {
	return template.FuncMap{
		"title":        f.title,
		"config":       f.config,
		"direction":    f.directionfn,
		"entity":       f.entity,
		"label":        f.label,
		"views":        f.views,
		"attribute":    f.attribute,
		"relationship": f.relationship,
	}
}

// title returns the title of the front matter, in double quotes, so that
// YAML reads any name as a string.
func (f *Funcs) title(name string) string {
	return fmt.Sprintf("%q", name)
}

// config returns the lines of the config of the front matter. It sets no
// theme or look, so that the viewer chooses them.
func (f *Funcs) config() []string {
	var lines []string
	if f.layout != "" {
		lines = append(lines, "layout: "+f.layout)
	}
	if f.pack {
		lines = append(lines, "zuzu.pack: true")
	}
	return lines
}

func (f *Funcs) directionfn() string {
	return f.direction
}

// name returns the name of a table with its schema.
func (f *Funcs) name(name string) string {
	if f.schema != "" && f.driver != "sqlite3" {
		return f.schema + "." + name
	}
	return name
}

// entity returns the id of the entity of a table: its name with its
// schema, as a word. The label of the entity holds the name.
func (f *Funcs) entity(name string) string {
	return word(f.name(name), false)
}

// label returns the name of a table with its schema, for the label of its
// entity. Mermaid has no escape for a double quote in a label, so it
// becomes a single quote.
func (f *Funcs) label(name string) string {
	return strings.ReplaceAll(f.name(name), `"`, "'")
}

// views returns the ids of the entities of the views, joined with commas.
// The template draws them with a dashed border.
func (f *Funcs) views(tables []xo.Table) string {
	var ids []string
	for _, t := range tables {
		if t.Type == "view" {
			ids = append(ids, f.entity(t.Name))
		}
	}
	return strings.Join(ids, ",")
}

// attribute returns a column as an attribute: its type, its name, its keys
// and its comment. Mermaid reads a type and a name only as words, so each
// other character becomes an underscore. A type or a name that changes at
// more than a space keeps its text in the comment, so that numeric(10,2)
// is numeric(10_2) with the comment numeric(10,2).
func (f *Funcs) attribute(t xo.Table, field xo.Field) string {
	typ := field.Type.Type
	switch {
	case field.Type.Prec != 0 && field.Type.Scale != 0:
		typ += fmt.Sprintf("(%d,%d)", field.Type.Prec, field.Type.Scale)
	case field.Type.Prec != 0:
		typ += fmt.Sprintf("(%d)", field.Type.Prec)
	}
	if field.Type.IsArray {
		typ += "[]"
	}
	parts := []string{word(typ, true), word(field.Name, false)}
	if keys := keys(t, field); len(keys) != 0 {
		parts = append(parts, strings.Join(keys, ", "))
	}
	var notes []string
	if parts[1] != field.Name {
		notes = append(notes, field.Name)
	}
	if parts[0] != strings.ReplaceAll(typ, " ", "_") {
		notes = append(notes, typ)
	}
	if comment := strings.Join(append(notes, field.Comment), " "); strings.TrimSpace(comment) != "" {
		parts = append(parts, quote(comment))
	}
	return strings.Join(parts, " ")
}

// relationship returns a foreign key as a relationship from the table it
// refers to, to the table that has it. The end at the referred table is
// exactly one when each column of the key is not null, and zero or one
// otherwise. The end at the table is zero or one when the columns of the
// key are unique, and zero or more otherwise. The line is solid when the
// columns are part of the primary key, which makes the relationship
// identifying, and dashed otherwise.
func (f *Funcs) relationship(t xo.Table, fkey xo.ForeignKey) string {
	from := "||"
	for _, field := range fkey.Fields {
		if field.Type.Nullable {
			from = "|o"
		}
	}
	to := "o{"
	if unique(t, fkey.Fields) {
		to = "o|"
	}
	line := ".."
	if identifying(t, fkey.Fields) {
		line = "--"
	}
	var label string
	switch f.edgeLabel {
	case "columns", "":
		label = names(fkey.Fields)
		if len(fkey.Fields) > 1 {
			label = "(" + label + ")"
		}
	case "name":
		label = fkey.Name
	}
	return fmt.Sprintf("%s %s%s%s %s : %s", f.entity(fkey.RefTable), from, line, to, f.entity(t.Name), quote(label))
}

// keys returns the keys of a column: PK when it is part of the primary key,
// FK when it is part of a foreign key, and UK when a unique index holds it
// alone.
func keys(t xo.Table, field xo.Field) []string {
	var keys []string
	if field.IsPrimary || has(t.PrimaryKeys, field.Name) {
		keys = append(keys, "PK")
	}
	for _, fkey := range t.ForeignKeys {
		if has(fkey.Fields, field.Name) {
			keys = append(keys, "FK")
			break
		}
	}
	for _, index := range t.Indexes {
		if index.IsUnique && !index.IsPrimary && len(index.Fields) == 1 && index.Fields[0].Name == field.Name {
			keys = append(keys, "UK")
			break
		}
	}
	return keys
}

// unique reports whether the columns are the primary key or the columns of
// a unique index, in any order.
func unique(t xo.Table, fields []xo.Field) bool {
	if same(t.PrimaryKeys, fields) {
		return true
	}
	for _, index := range t.Indexes {
		if (index.IsUnique || index.IsPrimary) && same(index.Fields, fields) {
			return true
		}
	}
	return false
}

// identifying reports whether each column is part of the primary key.
func identifying(t xo.Table, fields []xo.Field) bool {
	for _, field := range fields {
		if !field.IsPrimary && !has(t.PrimaryKeys, field.Name) {
			return false
		}
	}
	return len(fields) != 0
}

// same reports whether two lists hold the same columns, in any order.
func same(a, b []xo.Field) bool {
	if len(a) == 0 || len(a) != len(b) {
		return false
	}
	for _, field := range b {
		if !has(a, field.Name) {
			return false
		}
	}
	return true
}

// has reports whether the list holds the column.
func has(fields []xo.Field, name string) bool {
	return slices.ContainsFunc(fields, func(field xo.Field) bool {
		return field.Name == name
	})
}

// names joins the names of the columns.
func names(fields []xo.Field) string {
	s := make([]string, len(fields))
	for i, field := range fields {
		s[i] = field.Name
	}
	return strings.Join(s, ", ")
}

// word returns the text as a word that Mermaid reads as an id, or as the
// type or the name of an attribute. It starts with a letter or an
// underscore, and holds only letters, digits, underscores and dashes. A
// type can also hold parentheses and brackets, as varchar(40) and text[].
func word(s string, typ bool) string {
	allowed := wordChars
	if typ {
		allowed += "()[]"
	}
	b := []byte(s)
	for i := range b {
		if !strings.ContainsRune(allowed, rune(b[i])) {
			b[i] = '_'
		}
	}
	if len(b) == 0 || !strings.ContainsRune(startChars, rune(b[0])) {
		b = append([]byte{'_'}, b...)
	}
	return string(b)
}

// startChars are the characters that can start a word, and wordChars the
// characters that a word can hold. The template runs in yaegi, so word uses
// strings.ContainsRune and not a switch on ranges of bytes.
const (
	startChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz_"
	wordChars  = startChars + "0123456789-"
)

// quote returns the text in double quotes. Mermaid has no escape for a
// double quote, so it becomes a single quote, and each run of white space
// becomes one space.
func quote(s string) string {
	s = strings.ReplaceAll(s, `"`, "'")
	return `"` + strings.Join(strings.Fields(s), " ") + `"`
}

// Context keys.
var (
	PackKey      xo.ContextKey = "pack"
	LayoutKey    xo.ContextKey = "layout"
	DirectionKey xo.ContextKey = "direction"
	EdgeLabelKey xo.ContextKey = "edge-label"
)

// Pack returns pack from the context.
func Pack(ctx context.Context) bool {
	b, _ := ctx.Value(PackKey).(bool)
	return b
}

// Layout returns the layout from the context.
func Layout(ctx context.Context) string {
	s, _ := ctx.Value(LayoutKey).(string)
	return s
}

// Direction returns the direction from the context.
func Direction(ctx context.Context) string {
	s, _ := ctx.Value(DirectionKey).(string)
	return s
}

// EdgeLabel returns the relationship label from the context.
func EdgeLabel(ctx context.Context) string {
	s, _ := ctx.Value(EdgeLabelKey).(string)
	return s
}
