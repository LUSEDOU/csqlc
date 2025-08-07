package reader

import (
	"bufio"
	"slices"
	"strings"

	"github.com/LUSEDOU/csqlc/internal/reader/common"
	pb "github.com/LUSEDOU/csqlc/proto"
)

type SqlParser interface {
	ParseQuery(file *bufio.Reader) (*pb.Catalog, error)
}

type sqlParser struct {
	m common.MetadataParser
}

func NewSqlParser() SqlParser {
	return &sqlParser{}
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

func isMetadataDirective(m *common.Metadata) bool {
	return m.Type == metaQueryName ||
		m.Type == metaQueryParam ||
		m.Type == metaQueryField ||
		m.Type == metaQueryType
}

func (p *sqlParser) ParseQuery(file *bufio.Reader) (*pb.Catalog, error) {
	queries := p.separateInQueries(file)

	catalog := &pb.Catalog{}

	first := queries[0]
	for _, meta := range first.metadata {
		if !isMetadataDirective(&meta) {
			catalog.Metadata.Kv[meta.Type] = strings.Join(meta.Values, " ")
		}
	}

	for i, q := range queries {
		nameI := slices.IndexFunc(q.metadata, func(m common.Metadata) bool {
			return m.Type == metaQueryName
		})
		var name string
		if nameI == -1 || len(q.metadata[nameI].Values) == 0 {
			name = "Query" + string(i+1) // Default name if not specified
		} else {
			name = q.metadata[nameI].Values[0]
		}

		var Params []*pb.Param
		var Fields []*pb.Field
		for _, meta := range q.metadata {
			if meta.Type == metaQueryParam {
				if len(meta.Values) == 0 {
					continue // Skip if no values are provided
				}
			}
		}



		queryProto := &pb.Query{
			Sql:      strings.Join(q.sql, "\n"),
			Name:     name,
		}

		for _, meta := range q.metadata {
			queryProto.Metadata = append(queryProto.Metadata, &pb.Metadata{
				Type:   meta.Type,
				Values: meta.Values,
			})
		}

		catalog.Queries = append(catalog.Queries, queryProto)
	}

	return catalog, nil
}

func (p *sqlParser) separateInQueries(file *bufio.Reader) []query {
	var queries []query
	var currentQuery query

	scanner := bufio.NewScanner(file)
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

	return queries
}
