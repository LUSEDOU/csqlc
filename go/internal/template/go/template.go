package templagego

import (
	"fmt"
	"io"
	"text/template"

	"github.com/LUSEDOU/csqlc/internal/tmplfuncs"
	internal "github.com/LUSEDOU/csqlc/internal/template"
	pb "github.com/LUSEDOU/csqlc/proto"
)

const tmplName = "templates/go.tmpl.go"

type goTemplate struct {
	t *template.Template
}

func NewTemplate() internal.Template {
	t := template.Must(template.New(tmplName).Funcs(template.FuncMap{
		"pascal":   tmplfuncs.PascalCase,
		"camel":    tmplfuncs.CamelCase,
		"backtick": tmplfuncs.Backtick,
	}).ParseFiles(tmplName))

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
