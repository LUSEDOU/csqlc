package reader

import (
	"bufio"
	"fmt"
	"regexp"
	"strings"

	"github.com/LUSEDOU/csqlc/internal/reader/common"
	pb "github.com/LUSEDOU/csqlc/proto"
	// "slices"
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
	metaQueryName  = "name"
	metaQueryParam = "param"
	metaQueryField = "field"
	metaQueryType  = "type"
)

const typeRegex = "`" + `?([a-zA-Z0-9_]+)` + "`" + `?\s*,?\s*--\s*@type\s*:?\s*([a-zA-Z0-9_.*\[\]\{\},\s]+)`

func isMetadataDirective(m *common.Metadata) bool {
	return m.Type == metaQueryName || m.Type == metaQueryParam || m.Type == metaQueryField || m.Type == metaQueryType
}

func (p *sqlParser) hasTypeDirective(line string) bool {
	return p.typeRe.MatchString(line)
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
		qp.Name = "Query" + string(rune(i+1))

		for _, meta := range q.metadata {
			switch meta.Type {
			case metaQueryName:
				if len(meta.Values) >= 1 {
					qp.Name = meta.Values[0]
				}
			case metaQueryParam:
				if len(meta.Values) >= 1 {
					ptype := "any"
					if len(meta.Values) >= 2 {
						ptype = meta.Values[1]
					}

					qp.Params = append(qp.Params, &pb.Param{
						Name: meta.Values[0],
						Type: ptype,
					})
				}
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
					line = strings.TrimSpace(line[:index])
				}
			}
			sql.WriteString(strings.TrimSpace(line) + "\n")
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
