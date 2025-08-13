package reader

import (
	"bufio"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/LUSEDOU/csqlc/internal/reader/common"
	pb "github.com/LUSEDOU/csqlc/proto"
)

type SQLParser interface {
	ParseQuery(scanner *bufio.Scanner) (*pb.Catalog, error)
}

type sqlParser struct {
	m      common.MetadataParser
	typeRe *regexp.Regexp
}

func NewSQLParser() SQLParser {
	return &sqlParser{
		m:      common.NewMetadataParser(),
		typeRe: regexp.MustCompile(typeRegex),
	}
}

type query struct {
	sql      []string
	metadata []common.Metadata
}

const (
	// Metadata directives
	metaQueryName      = "name"
	metaQueryParam     = "param"
	metaQueryField     = "field"
	metaQueryType      = "type"
	DEFAULT_PARAM_TYPE = "any"
)

const typeRegex = "`" + `?([a-zA-Z0-9_]+)` + "`" + `?\s*,?\s*--\s*@type\s*:?\s*([a-zA-Z0-9_.*\[\]\{\},\s]+)`

func isMetadataDirective(m *common.Metadata) bool {
	return m.Type == metaQueryName || m.Type == metaQueryParam || m.Type == metaQueryField || m.Type == metaQueryType
}

func (p *sqlParser) hasTypeDirective(line string) bool {
	return p.typeRe.MatchString(line)
}

// Get the next non-nil index of a slice, starting from the current index.
// If the list is exhausted, it returns the length of the slice.
func getNextNilIndex[T any](slice []*T, current int) int {
	for i := current + 1; i < len(slice); i++ {
		if slice[i] == nil {
			return i
		}
	}
	return len(slice)
}

func parseParam(metadatas []common.Metadata) ([]*pb.Param, error) {
	var params []*pb.Param
	i := 0
	for _, meta := range metadatas {
		if len(meta.Values) == 0 {
			continue // Skip if no values are provided
		}

		if len(meta.Values) == 1 {
			p := &pb.Param{
				Name: meta.Values[0],
				Type: DEFAULT_PARAM_TYPE,
			}
			if len(params) <= i {
				params = append(params, p)
			} else {
				//
				params[i] = p
			}
			i = getNextNilIndex(params, i+1)
			continue // Skip if only the name is provided
		}

		pType := DEFAULT_PARAM_TYPE

		j := 1
		v := meta.Values[j]
		if v != "*" && v != "@pos" {
			pType = v
			j = 2
		}

		if len(meta.Values) <= j+1 {
			p := &pb.Param{
				Name: meta.Values[0],
				Type: pType,
			}
			if len(params) <= i {
				params = append(params, p)
			} else {
				params[i] = p
			}
			i = getNextNilIndex(params, i+1)
			continue
		}

		// Handle additional values if they exist
		v = meta.Values[j]
		// "--@param x * 3" means repeat the param 3 times
		if v == "*" {
			vn := meta.Values[j+1]
			n, err := strconv.Atoi(vn)
			if err != nil {
				return nil, fmt.Errorf("invalid number of elements for param %s: %v", meta.Values[0], err)
			}

			// i is the current index and n is the number of repeated elements
			if len(params) <= i {
				for range n {
					params = append(params, &pb.Param{
						Name: meta.Values[0],
						Type: pType,
					})
				}
			} else {
				for range n {
					params[i] = &pb.Param{
						Name: meta.Values[0],
						Type: pType,
					}
				}
			}
			i = getNextNilIndex(params, i+n)
			// "--@param x @pos 1 5 6" means this param should be in the index 1, 5 and 6
		} else if v == "@pos" {
			for _, posStr := range meta.Values[j+1:] {
				pos, err := strconv.Atoi(posStr)
				if err != nil {
					return nil, fmt.Errorf("invalid position for param %s: %v", meta.Values[0], err)
				}

				// Ensure the params slice is large enough
				if pos >= len(params) {
					for len(params) <= pos {
						params = append(params, nil)
					}
				}

				params[pos] = &pb.Param{
					Name: meta.Values[0],
					Type: pType,
				}

				if pos == i {
					i = getNextNilIndex(params, i)
				}
			}
		} else {
			p := &pb.Param{
				Name: meta.Values[0],
				Type: pType,
			}
			if len(params) <= i {
				params = append(params, p)
			} else {
				params[i] = p
			}
		}
	}
	return params, nil
}

func (p *sqlParser) parseTypeDirective(line string) *pb.Field {
	match := p.typeRe.FindStringSubmatch(line)
	if len(match) < 3 {
		return nil
	}

	return &pb.Field{
		Name: match[1],
		Type: match[2],
	}
}

func (p *sqlParser) ParseQuery(scanner *bufio.Scanner) (*pb.Catalog, error) {
	queries, err := p.separateInQueries(scanner)
	if err != nil {
		return nil, fmt.Errorf("error separating queries: %v", err)
	}

	catalog := pb.NewCatalog()

	first := queries[0]
	indexQueryMetadata := -1

	for i, meta := range first.metadata {
		if !isMetadataDirective(&meta) {
			catalog.Metadata.Kv[meta.Type] = strings.Join(meta.Values, " ")
		} else {
			indexQueryMetadata = i
			break
		}

	}
	if indexQueryMetadata != -1 {
		queries[0].metadata = first.metadata[indexQueryMetadata:]
	}

	for i, q := range queries {
		if len(q.sql) == 0 {
			continue // Skip empty queries
		}

		qp := pb.NewQuery()
		qp.Name = "Query" + strconv.Itoa(i+1) // Default name if not specified

		var params []common.Metadata
		for _, meta := range q.metadata {
			switch meta.Type {
			case metaQueryName:
				if len(meta.Values) >= 1 {
					qp.Name = meta.Values[0]
				}
			case metaQueryParam:
				params = append(params, meta)
			case metaQueryField:
				if len(meta.Values) >= 1 {
					ftype := "any"
					if len(meta.Values) >= 2 {
						ftype = meta.Values[1]
					}
					qp.Fields = append(qp.Fields, &pb.Field{
						Name: meta.Values[0],
						Type: ftype,
					})
				}
			default:
				values := ""
				if len(meta.Values) == 1 {
					values = meta.Values[0]
				} else if len(meta.Values) > 1 {
					values = strings.Join(meta.Values, " ")
				}

				qp.Metadata.Kv[meta.Type] = values
			}
		}

		// Parse parameters from metadata
		pparams, err := parseParam(params)
		if err != nil {
			return nil, fmt.Errorf("error parsing parameters: %v", err)
		}
		qp.Params = pparams


		// Join the SQL lines into a single string
		sql := strings.Builder{}
		for _, line := range q.sql {
			if p.hasTypeDirective(line) {
				// Extract the type directive and update the corresponding field or param
				field := p.parseTypeDirective(line)
				qp.Fields = append(qp.Fields, field)

				// Remove the type directive from the SQL line
				index := strings.Index(line, "--")
				if index != -1 {
					line = line[:index]
				}
			}
			sql.WriteString(line)
			sql.WriteString("\n")
		}
		qp.Sql = strings.TrimSpace(sql.String())
		catalog.Queries = append(catalog.Queries, qp)
	}

	return catalog, nil
}

func (p *sqlParser) separateInQueries(scanner *bufio.Scanner) ([]query, error) {
	var queries []query
	var currentQuery query

	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		if p.m.IsMatch(line) {
			// If the line matches a metadata directive, parse it
			metadata := p.m.ParseMetadata(line)
			currentQuery.metadata = append(currentQuery.metadata, metadata...)
			continue
		}

		// If a semicolon is found, split the line and treat it as a complete
		if strings.Contains(line, ";") {
			currentQuery.sql = append(currentQuery.sql, strings.TrimSuffix(line, ";"))
			queries = append(queries, currentQuery)
			currentQuery = query{} // Reset for the next query
		} else {
			// Otherwise, treat the line as part of the current query
			currentQuery.sql = append(currentQuery.sql, line)
		}
	}

	if len(currentQuery.sql) > 0 || len(currentQuery.metadata) > 0 {
		queries = append(queries, currentQuery)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading input: %v", err)
	}

	return queries, nil
}
