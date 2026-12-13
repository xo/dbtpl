{{ define "query" }}
{{- $q := .Data -}}
{{- if $q.Comment -}}
// {{ $q.Comment | eval (func_name_context $q) }}
{{- else -}}
// {{ func_name_context $q }} runs a custom query{{ if $q.Exec }} as a [sql.Result]{{ else if not $q.Flat }}, returning results as [{{ $q.Type.GoName }}]{{ end }}.
{{- end }}
{{ func_context $q }} {
	// query
	{{ querystr $q }}
{{- if $q.Exec }}
	// run
	logf({{ names "" "sqlstr" $q }})
	return {{ db "Exec" $q }}
{{- else if $q.Flat }}
	// run
	logf({{ names "" "sqlstr" $q }})
{{ range $q.Type.Fields -}}
	var {{ .GoName }} {{ type .Type }}
{{ end -}}
	if err := {{ db "QueryRow" $q }}.Scan({{ names "&" $q.Type.Fields }}); err != nil {
		return {{ zero $q.Type.Fields "logerror(err)" }}
	}
	return {{ names "" $q.Type "nil" }}
{{- else }}
	// run
	scan := func(s rowScanner) (*{{ type $q.Type.GoName }}, error) {
		var v {{ type $q.Type.GoName }}
		if err := s.Scan({{ names "&v." $q.Type.Fields }}); err != nil {
			return nil, err
		}
		return &v, nil
	}
{{- if $q.One }}
	return {{ query_call "queryRow" "scan" $q }}
{{- else }}
	return {{ query_call "queryRows" "scan" $q }}
{{- end }}
{{- end }}
}

{{ if context_both -}}
{{- if $q.Comment -}}
// {{ $q.Comment | eval (func_name $q) }}
{{- else -}}
// {{ func_name $q }} runs a custom query{{ if $q.Exec }} as a [sql.Result]{{ else if not $q.Flat }}, returning results as [{{ $q.Type.GoName }}]{{ end }}.
{{- end }}
{{ func $q }} {
	return {{ func_name_context $q }}({{ names_all "" "context.Background()" "db" $q }})
}
{{- end }}
{{ end }}

{{ define "typedef" }}
{{- $q := .Data -}}
{{- if $q.Comment -}}
// {{ $q.Comment | eval $q.GoName }}
{{- else -}}
// {{ $q.GoName }} represents a row from '{{ schema $q.SQLName }}'.
{{- end }}
type {{ $q.GoName }} struct {
{{ range $q.Fields -}}
    {{ field . }}
{{ end -}}
}
{{ end }}
