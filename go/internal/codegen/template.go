package template

import (
	"io"
	"text/template"

	pb "github.com/LUSEDOU/csqlc/proto"
)

type Template interface {
	Write(catalog *pb.Catalog, writer io.Writer) error
	Template() *template.Template
}
