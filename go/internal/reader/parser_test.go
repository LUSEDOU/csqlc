package reader

import (
	"regexp"
	"testing"

	pb "github.com/LUSEDOU/csqlc/proto"
)

var tests = []struct {
	name        string
	input       string
	expectMatch bool
	expectField *pb.Field
}{
	{
		name:        "valid type directive",
		input:       "column1 --@type: bool",
		expectMatch: true,
		expectField: &pb.Field{Name: "column1", Type: "bool"},
	},
	{
		name:        "valid type directive without :",
		input:       "column2 --@type bool",
		expectMatch: true,
		expectField: &pb.Field{Name: "column2", Type: "bool"},
	},
	{
		name:        "valid type directive with spaces",
		input:       "column3 -- @type: string",
		expectMatch: true,
		expectField: &pb.Field{Name: "column3", Type: "string"},
	},
	{
		name:        "valid type directive without spaces",
		input:       "column--@type:string",
		expectMatch: true,
		expectField: &pb.Field{Name: "column", Type: "string"},
	},
	{
		name:        "valid type directive with complex type",
		input:       "column4 --@type: map[string]int",
		expectMatch: true,
		expectField: &pb.Field{Name: "column4", Type: "map[string]int"},
	},
	{
		name:        "valid type directive with imported type",
		input:       "column5 --@type: time.Time",
		expectMatch: true,
		expectField: &pb.Field{Name: "column5", Type: "time.Time"},
	},
	{
		name:        "valid type directive with alias",
		input:       "column6 --@type: mypkg.MyType",
		expectMatch: true,
		expectField: &pb.Field{Name: "column6", Type: "mypkg.MyType"},
	},
	{
		name:        "valid type directive with multiple spaces",
		input:       "column7 --@type:    int",
		expectMatch: true,
		expectField: &pb.Field{Name: "column7", Type: "int"},
	},
	{
		name:        "invalid type directive with no value",
		input:       "column8 --@type:",
		expectMatch: false,
		expectField: nil, // No field should be created
	},
	{
		name:        "invalid type directive with no column",
		input:       "--@type",
		expectMatch: false,
		expectField: nil, // No field should be created
	},
	{
		name:        "invalid type directive with no @",
		input:       "column9 --type: string",
		expectMatch: false,
		expectField: nil, // No field should be created
	},
	{
		name:        "valid type directive with suffix comma",
		input:       "column10, --@type: string",
		expectMatch: true,
		expectField: &pb.Field{Name: "column10", Type: "string"},
	},
	{
		name:        "valid type directive with prefix comma",
		input:       ",column11 --@type: string",
		expectMatch: true,
		expectField: &pb.Field{Name: "column11", Type: "string"},
	},
	{
		name:        "valid type directive with multiple columns",
		input:       "column12, column13 --@type: string",
		expectMatch: true,
		expectField: &pb.Field{Name: "column13", Type: "string"},
	},
	{
		name:        "valid type directive with alias",
		input:       "column14 as col14 --@type: string",
		expectMatch: true,
		expectField: &pb.Field{Name: "col14", Type: "string"},
	},
	{
		name:        "valid type directive with backticks",
		input:       "`column15` --@type: string",
		expectMatch: true,
		expectField: &pb.Field{Name: "column15", Type: "string"},
	},
	{
		name:        "valid type directive with backticks and alias",
		input:       "column16 as `col16` --@type: string",
		expectMatch: true,
		expectField: &pb.Field{Name: "col16", Type: "string"},
	},
	{
		name:        "valid type directive with backticks and suffix and prefix comma",
		input:       "`column17`, --@type: string",
		expectMatch: true,
		expectField: &pb.Field{Name: "column17", Type: "string"},
	},
	{
		name:        "valid type directive with backticks and prefix comma",
		input:       ",`column18` --@type: string",
		expectMatch: true,
		expectField: &pb.Field{Name: "column18", Type: "string"},
	},
	{
		name:        "valid type directive with backticks and multiple columns",
		input:       "`column19`, `column20` --@type: string",
		expectMatch: true,
		expectField: &pb.Field{Name: "column20", Type: "string"},
	},
}

func Test_TypeRegex(t *testing.T) {

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			regex, err := regexp.Compile(typeRegex)
			if err != nil {
				t.Fatalf("Failed to compile regex: %v", err)
			}

			matches := regex.MatchString(tt.input)

			if matches != tt.expectMatch {
				t.Errorf("Expected match: %v, got: %v for input: %s", tt.expectMatch, matches, tt.input)
			}
		})
	}
}

func Test_sqlParser_ParseTypeDirective(t *testing.T) {
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewSQLParser().(*sqlParser)

			if p.hasTypeDirective(tt.input) != tt.expectMatch {
				t.Errorf("Expected hasTypeDirective to return %v, got %v for input: %s", tt.expectMatch, p.hasTypeDirective(tt.input), tt.input)
			}

			field := p.parseTypeDirective(tt.input)

			if (field != nil) != tt.expectMatch {
				t.Errorf("Expected ParseTypeDirective to return field: %v, got: %v for input: %s", tt.expectField, field, tt.input)
			}

			if tt.expectField != nil && field != nil {
				if field.Name != tt.expectField.Name || field.Type != tt.expectField.Type {
					t.Errorf("Expected field to be: %+v, got: %+v for input: %s", tt.expectField, field, tt.input)
				}
			}
		})
	}
}
