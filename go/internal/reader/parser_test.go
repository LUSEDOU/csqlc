package reader

import (
	"testing"

	"github.com/LUSEDOU/csqlc/internal/reader/common"
	pb "github.com/LUSEDOU/csqlc/proto"
)

func Test_sqlParser_parseDirective(t *testing.T) {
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

func Test_getNextNilIndex(t *testing.T) {
	tests := []struct {
		name    string
		slice   []*any
		current int
		want    int
	}{
		{
			name:    "nil at index 2",
			slice:   []*any{new(any), new(any), nil, new(any)},
			current: 0,
			want:    2,
		},
		{
			name:    "nil at index 1",
			slice:   []*any{new(any), nil, new(any), new(any)},
			current: 0,
			want:    1,
		},
		{
			name:    "nil at index 3",
			slice:   []*any{new(any), new(any), new(any), nil},
			current: 0,
			want:    3,
		},
		{
			name:    "no nil, return length",
			slice:   []*any{new(any), new(any), new(any)},
			current: 0,
			want:    3,
		},
		{
			name:    "start from index 2, nil at index 3",
			slice:   []*any{new(any), new(any), new(any), nil},
			current: 2,
			want:    3,
		},
		{
			name:    "start from index 3, no nil",
			slice:   []*any{new(any), new(any), new(any), nil},
			current: 3,
			want:    4,
		},
		{
			name:    "start before nils",
			slice:   []*any{nil, nil, nil, new(any)},
			current: 2,
			want:    4,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getNextNilIndex(tt.slice, tt.current); got != tt.want {
				t.Errorf("getNextNilIndex() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_parseParam(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		metadatas []common.Metadata
		want      []*pb.Param
		wantErr   bool
	}{
		{
			name: "single param with name only",
			metadatas: []common.Metadata{
				{Values: []string{"param1"}},
			},
			want: []*pb.Param{
				{Name: "param1", Type: DEFAULT_PARAM_TYPE},
			},
			wantErr: false,
		},
		{
			name: "single param with name and type",
			metadatas: []common.Metadata{
				{Values: []string{"param2", "int"}},
			},
			want: []*pb.Param{
				{Name: "param2", Type: "int"},
			},
			wantErr: false,
		},
		{
			name: "multiple params with names only",
			metadatas: []common.Metadata{
				{Values: []string{"param1"}},
				{Values: []string{"param2"}},
			},
			want: []*pb.Param{
				{Name: "param1", Type: DEFAULT_PARAM_TYPE},
				{Name: "param2", Type: DEFAULT_PARAM_TYPE},
			},
			wantErr: false,
		},
		{
			name: "multiple params with names and types",
			metadatas: []common.Metadata{
				{Values: []string{"param1", "string"}},
				{Values: []string{"param2", "int"}},
			},
			want: []*pb.Param{
				{Name: "param1", Type: "string"},
				{Name: "param2", Type: "int"},
			},
			wantErr: false,
		},
		{
			name: "param with name, type and values ignored",
			metadatas: []common.Metadata{
				{Values: []string{"param1", "string", "extra", "values"}},
			},
			want: []*pb.Param{
				{Name: "param1", Type: "string"},
			},
			wantErr: false,
		},
		{
			name: "param with type and repeating",
			metadatas: []common.Metadata{
				{Values: []string{"param1", "string", "*", "3"}},
			},
			want: []*pb.Param{
				{Name: "param1", Type: "string"},
				{Name: "param1", Type: "string"},
				{Name: "param1", Type: "string"},
			},
			wantErr: false,
		},
		{
			name: "param without type and repeating",
			metadatas: []common.Metadata{
				{Values: []string{"param1", "*", "2"}},
			},
			want: []*pb.Param{
				{Name: "param1", Type: DEFAULT_PARAM_TYPE},
				{Name: "param1", Type: DEFAULT_PARAM_TYPE},
			},
			wantErr: false,
		},
		{
			name: "param with repeating without count",
			metadatas: []common.Metadata{
				{Values: []string{"param1", "string", "*"}},
			},
			want: []*pb.Param{
				{Name: "param1", Type: "string"},
			},
			wantErr: false,
		},
		{
			name: "param with invalid repeating count",
			metadatas: []common.Metadata{
				{Values: []string{"param1", "string", "*", "invalid"}},
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "multiple params with repeating",
			metadatas: []common.Metadata{
				{Values: []string{"param1", "string", "*", "2"}},
				{Values: []string{"param2", "int", "*", "3"}},
			},
			want: []*pb.Param{
				{Name: "param1", Type: "string"},
				{Name: "param1", Type: "string"},
				{Name: "param2", Type: "int"},
				{Name: "param2", Type: "int"},
				{Name: "param2", Type: "int"},
			},
			wantErr: false,
		},
		{
			name: "param with type and positional indicator",
			metadatas: []common.Metadata{
				{Values: []string{"param1", "string", "@pos", "0", "2"}},
			},
			want: []*pb.Param{
				{Name: "param1", Type: "string"},
				nil,
				{Name: "param1", Type: "string"},
			},
			wantErr: false,
		},
		{
			name: "param without type and positional indicator",
			metadatas: []common.Metadata{
				{Values: []string{"param1", "@pos", "1", "3"}},
			},
			want: []*pb.Param{
				nil,
				{Name: "param1", Type: DEFAULT_PARAM_TYPE},
				nil,
				{Name: "param1", Type: DEFAULT_PARAM_TYPE},
			},
			wantErr: false,
		},
		{
			name: "param with positional indicator without count",
			metadatas: []common.Metadata{
				{Values: []string{"param1", "string", "@pos"}},
			},
			want: []*pb.Param{
				{Name: "param1", Type: "string"},
			},
			wantErr: false,
		},
		{
			name: "param with invalid positional count",
			metadatas: []common.Metadata{
				{Values: []string{"param1", "string", "@pos", "invalid"}},
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "multiple params with positional",
			metadatas: []common.Metadata{
				{Values: []string{"param1", "string", "@pos", "0", "2"}},
				{Values: []string{"param2", "int", "@pos", "1"}},
			},
			want: []*pb.Param{
				{Name: "param1", Type: "string"},
				{Name: "param2", Type: "int"},
				{Name: "param1", Type: "string"},
			},
			wantErr: false,
		},
		{
			name: "multiple params with positional and inferred positions",
			metadatas: []common.Metadata{
				{Values: []string{"param1", "string", "@pos", "0", "2"}},
				{Values: []string{"param2", "int"}},
			},
			want: []*pb.Param{
				{Name: "param1", Type: "string"},
				{Name: "param2", Type: "int"},
				{Name: "param1", Type: "string"},
			},
			wantErr: false,
		},
		{
			name: "complex case with positional and repeating",
			metadatas: []common.Metadata{
				{Values: []string{"param1", "string", "*", "2"}},
				{Values: []string{"param2", "int", "@pos", "2", "4"}},
				{Values: []string{"param3", "bool"}},
			},
			want: []*pb.Param{
				{Name: "param1", Type: "string"},
				{Name: "param1", Type: "string"},
				{Name: "param2", Type: "int"},
				{Name: "param3", Type: "bool"},
				{Name: "param2", Type: "int"},
			},
		},
		{
			name: "multiple params with mixed types and positional",
			metadatas: []common.Metadata{
				{Values: []string{"param1", "string", "@pos", "0", "4"}},
				{Values: []string{"param2", "int", "@pos", "1", "2"}},
				{Values: []string{"param3", "bool"}},
				{Values: []string{"param4", "float"}},
			},
			want: []*pb.Param{
				{Name: "param1", Type: "string"},
				{Name: "param2", Type: "int"},
				{Name: "param2", Type: "int"},
				{Name: "param3", Type: "bool"},
				{Name: "param1", Type: "string"},
				{Name: "param4", Type: "float"},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseParam(tt.metadatas)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseParam() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && len(got) != len(tt.want) {
				t.Errorf("parseParam() got = %v, want %v", got, tt.want)
				return
			}
			for i := range got {
				if got[i] == nil && tt.want[i] == nil {
					continue
				}
				if got[i] == nil || tt.want[i] == nil || got[i].Name != tt.want[i].Name || got[i].Type != tt.want[i].Type {
					t.Errorf("parseParam() got[%d] = %+v, want[%d] = %+v", i, got[i], i, tt.want[i])
				}
			}
		})
	}
}
