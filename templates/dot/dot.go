//go:build dbtpl

package dot

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"text/template"

	"github.com/xo/ox/strcase"

	"github.com/xo/dbtpl/loader"
	xo "github.com/xo/dbtpl/types"
)

// Init registers the template.
func Init(ctx context.Context, f func(xo.TemplateType)) error {
	f(xo.TemplateType{
		Modes: []string{"schema"},
		Flags: []xo.Flag{
			{
				ContextKey: DefaultsKey,
				Type:       "string",
				Desc:       "default statements",
				Default:    "node [shape=none, margin=0]",
			},
			{
				ContextKey: BoldKey,
				Type:       "bool",
				Desc:       "bold header row",
			},
			{
				ContextKey: ColorKey,
				Type:       "string",
				Desc:       "header color",
				Default:    "lightblue",
			},
			{
				ContextKey: RowKey,
				Type:       "string",
				Desc:       "row value template",
				Default:    "{{ .Name }}: {{ .Type.Type }}",
			},
			{
				ContextKey: DirectionKey,
				Type:       "bool",
				Desc:       "enable edge directions",
				Default:    true,
			},
			{
				ContextKey: EdgeLabelKey,
				Type:       "string",
				Desc:       "edge label: the foreign key name, its columns, or none",
				Enums:      []string{"name", "columns", "none"},
			},
		},
		Funcs: NewFuncs,
		Process: func(ctx context.Context, _ string, set *xo.Set, emit func(xo.Template)) error {
			if len(set.Schemas) == 0 {
				return errors.New("dot template must be passed at least one schema")
			}
			for _, schema := range set.Schemas {
				emit(xo.Template{
					Partial:  "dot",
					Dest:     "dbtpl.dbtpl.dot",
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
	defaults  []string
	bold      bool
	color     string
	row       *template.Template
	direction bool
	edgeLabel string
}

// NewFuncs creates a set of template funcs for the context.
func NewFuncs(ctx context.Context, _ string) (template.FuncMap, error) {
	driver, _, schema := xo.DriverDbSchema(ctx)
	// parse row template
	row, err := template.New("row").Parse(Row(ctx))
	if err != nil {
		return nil, err
	}
	funcs := &Funcs{
		driver:    string(loader.Profile(ctx).Family),
		schema:    schema,
		defaults:  Defaults(ctx),
		bold:      Bold(ctx),
		color:     Color(ctx),
		row:       row,
		direction: Direction(ctx),
		edgeLabel: EdgeLabel(ctx),
	}
	return funcs.FuncMap(), nil
}

// FuncMap returns the func map.
func (f *Funcs) FuncMap() template.FuncMap {
	return template.FuncMap{
		"schema":    f.schemafn,
		"defaults":  f.defaultsfn,
		"header":    f.header,
		"row":       f.rowfn,
		"edge":      f.edge,
		"edgeattrs": f.edgeattrs,
		"quotes":    quotes,
		"normalize": normalize,
	}
}

func (f *Funcs) header(text string) string {
	color := fmt.Sprintf(" bgcolor=%q", f.color)
	if f.color == "" {
		color = ""
	}
	if f.bold {
		text = "<B>" + text + "</B>"
	}
	return fmt.Sprintf("<td%s>%s</td>", color, text)
}

func (f *Funcs) rowfn(field xo.Field) string {
	buf := new(bytes.Buffer)
	if err := f.row.Funcs(f.FuncMap()).Execute(buf, field); err != nil {
		return fmt.Sprintf("[[ error: %v ]]", err)
	}
	return fmt.Sprintf(`<td align="left" PORT=%q>%s</td>`, field.Name, buf.String())
}

func (f *Funcs) edge(table xo.Table, fkey xo.ForeignKey, i int) string {
	node, toNode := f.schemafn(table.Name), f.schemafn(fkey.RefTable)
	row, toRow := quotes(fkey.Fields[i].Name), quotes(fkey.RefFields[i].Name)
	var dirFrom, dirTo string
	if f.direction {
		dirFrom, dirTo = ":e", ":w"
	}
	// "table":"col":e -> "reftable":"refcol":w
	return fmt.Sprintf("%s:%s%s -> %s:%s%s", node, row, dirFrom, toNode, toRow, dirTo)
}

// edgeattrs returns the attributes of the edge of the i-th field of a
// foreign key. The label draws at the middle of the edge, so that it stays
// beside its own edge where several edges end at the same column. The
// tooltip always holds the name of the foreign key. Only the edge of the
// first field of a foreign key on more than one column has a label, so that
// the label does not repeat.
func (f *Funcs) edgeattrs(fkey xo.ForeignKey, i int) string {
	attrs := []string{"tooltip=" + quotes(fkey.Name)}
	var label string
	switch f.edgeLabel {
	case "name", "":
		if i == 0 {
			label = fkey.Name
		}
	case "columns":
		label = fkey.Fields[i].Name + " → " + fkey.RefFields[i].Name
	}
	if label != "" {
		attrs = append([]string{"label=" + quotes(label)}, attrs...)
	}
	return strings.Join(attrs, ", ")
}

// schemafn takes a series of names and joins them with the schema name.
func (f *Funcs) schemafn(names ...string) string {
	s, n := f.schema, strings.Join(names, ".")
	switch {
	case s == "" && n == "":
		return ""
	case f.driver == "sqlite3":
		return quotes(n)
	}
	return quotes(s + "." + n)
}

func (f *Funcs) defaultsfn() []string {
	return f.defaults
}

func quotes(v string) string {
	return fmt.Sprintf("%q", v)
}

func normalize(v string) string {
	return strcase.CamelToSnakeIdentifier(strcase.ForceCamelIdentifier(v))
}

// Context keys.
var (
	DefaultsKey  xo.ContextKey = "defaults"
	DirectionKey xo.ContextKey = "direction"
	BoldKey      xo.ContextKey = "bold"
	RowKey       xo.ContextKey = "row"
	ColorKey     xo.ContextKey = "color"
	EdgeLabelKey xo.ContextKey = "edge-label"
)

// Defaults returns the default statements from the context. The flag is a
// string, so that the comma in "node [shape=none, margin=0]" does not split
// it. Separate more than one statement with a semicolon.
func Defaults(ctx context.Context) []string {
	switch v := ctx.Value(DefaultsKey).(type) {
	case string:
		if v != "" {
			return []string{v}
		}
	case []string:
		return v
	}
	return nil
}

// Bold returns bold from the context.
func Bold(ctx context.Context) bool {
	b, _ := ctx.Value(BoldKey).(bool)
	return b
}

// Color returns color from the context.
func Color(ctx context.Context) string {
	s, _ := ctx.Value(ColorKey).(string)
	return s
}

// Row returns row from the context.
func Row(ctx context.Context) string {
	s, _ := ctx.Value(RowKey).(string)
	return s
}

// Direction returns direction from the context.
func Direction(ctx context.Context) bool {
	b, _ := ctx.Value(DirectionKey).(bool)
	return b
}

// EdgeLabel returns the edge label from the context.
func EdgeLabel(ctx context.Context) string {
	s, _ := ctx.Value(EdgeLabelKey).(string)
	return s
}
