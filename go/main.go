package main

import (
	"database/sql"
	"github.com/LUSEDOU/csqlc/internal/tmplfuncs"
	pb "github.com/LUSEDOU/csqlc/proto"
	// "github.com/go-sql-driver/mysql"
	// "log"
	"fmt"
	"os"
	"text/template"
)

var db *sql.DB

func main() {
	tmpl := template.Must(template.New("go").Funcs(template.FuncMap{
		"pascal":   tmplfuncs.PascalCase,
		"camel":    tmplfuncs.CamelCase,
		"backtick": tmplfuncs.Backtick,
	}).ParseFiles("templates/go.tmpl.go"))

	catalog := &pb.Catalog{
		Queries: []*pb.Query{
			{
				Name: "get_user",
				Sql:  "SELECT * FROM users WHERE id = ?",
				Params: []*pb.Param{
					{Name: "id", Type: "int"},
				},
				Fields: []*pb.Field{
					{Name: "id", Type: "int"},
					{Name: "name", Type: "string"},
				},
			},
		},
		Metadata: &pb.Meta{
			Kv: map[string]string{
				"go_package": "main",
			},
		},
	}

	td := &TemplateData{
		PackageName: catalog.Metadata.Kv["go_package"],
		Queries:     catalog.Queries,
	}

	// params := make(map[string]any)
	// params["PackageName"] = catalog.Metadata.Kv["go_package"]
	// params["Queries"] = catalog.Queries

	if err := tmpl.ExecuteTemplate(os.Stdout, "file", td); err != nil {
		fmt.Fprintf(os.Stderr, "Error executing template: %v\n", err)
		return
	}
}

type TemplateData struct {
	PackageName string
	Queries     []*pb.Query
}
