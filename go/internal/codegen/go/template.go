package gotemplate

import (
	_ "embed"
	"fmt"
	"io"
	"regexp"
	"strings"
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
		"unique":   unique,
	}).Parse(tmpl))

	return &goTemplate{
		t: t,
	}
}

func unique(itmes []*pb.Param) []*pb.Param {
	seen := make(map[string]bool)
	var uniqueItems []*pb.Param
	for _, item := range itmes {
		if !seen[item.Name] {
			seen[item.Name] = true
			uniqueItems = append(uniqueItems, item)
		}
	}
	return uniqueItems
}

func (w *goTemplate) Write(catalog *pb.Catalog, writer io.Writer) error {
	packageName, ok := catalog.Metadata.Kv["go_package"]
	if !ok {
		packageName = "main" // Default package name if not specified
	}

	type fileParams struct {
		PackageName string
		Queries     []*pb.Query
		Imports     []string
	}
	params := &fileParams{
		PackageName: packageName,
		Queries:     catalog.Queries,
		Imports:     []string{"context", "database/sql", "fmt"},
	}

	if catalog.Metadata.Kv["go_imports"] != "" {
		// Split by spaces or commas
		rgx := regexp.MustCompile(`[ ,]+`)
		imports := rgx.Split(catalog.Metadata.Kv["go_imports"], -1)
		for _, imp := range imports {
			imp = strings.TrimSpace(imp)
			if imp != "" {
				params.Imports = append(params.Imports, imp)
			}
		}
	}

	if err := w.t.ExecuteTemplate(writer, "file", params); err != nil {
		return fmt.Errorf("error executing template: %w", err)
	}
	return nil
}

func (w *goTemplate) Template() *template.Template {
	return w.t
}
