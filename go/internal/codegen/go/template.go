package gotemplate

import (
	_ "embed"
	"fmt"
	"io"
	"text/template"

	internal "github.com/LUSEDOU/csqlc/internal/codegen"
	"github.com/LUSEDOU/csqlc/internal/tmplfuncs"
	pb "github.com/LUSEDOU/csqlc/proto"
)

type goTemplate struct {
	t *template.Template
}

//go:embed go.tmpl
var tmpl string

func NewTemplate() internal.Template {
	t := template.Must(template.New("go").Funcs(template.FuncMap{
		"pascal":   tmplfuncs.PascalCase,
		"camel":    tmplfuncs.CamelCase,
		"backtick": tmplfuncs.Backtick,
	}).Parse(tmpl))

	return &goTemplate{
		t: t,
	}
}

func (w *goTemplate) Write(catalog *pb.Catalog, writer io.Writer) error {
	packageName, ok := catalog.Metadata.Kv["go_package"]
	if !ok {
		packageName = "main" // Default package name if not specified
	}

	type fileParams struct {
		PackageName string
		Queries     []*pb.Query
	}
	params := &fileParams{
		PackageName: packageName,
		Queries:     catalog.Queries,
	}
	if err := w.t.ExecuteTemplate(writer, "file", params); err != nil {
		return fmt.Errorf("error executing template: %w", err)
	}
	return nil
}

func (w *goTemplate) Template() *template.Template {
	return w.t
}
