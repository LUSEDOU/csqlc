package main

import (
	"database/sql"
	pb "github.com/LUSEDOU/csqlc/proto"
	// "github.com/go-sql-driver/mysql"
	// "log"
	"fmt"
	"os"
	"strings"
	"text/template"
)

var db *sql.DB

func main() {
	tmpl := template.Must(template.New("go").Funcs(template.FuncMap{
		"pascal": pascalCase,
		"camel":  camelCase,
		"backtick": backtick,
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

func pascalCase(s string) string {
	parts := strings.Split(s, "_")
	for i, part := range parts {
		if len(part) > 0 {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}
	return strings.Join(parts, "")
}

func camelCase(s string) string {
	parts := strings.Split(s, "_")
	for i, part := range parts {
		if len(part) > 0 {
			if i == 0 {
				parts[i] = strings.ToLower(part[:1]) + part[1:]
			} else {
				parts[i] = strings.ToUpper(part[:1]) + part[1:]
			}
		}
	}
	return strings.Join(parts, "")
}

func backtick(s string) string {
	return "`" + s + "`"
}
