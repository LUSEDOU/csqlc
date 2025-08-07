package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"

	pb "github.com/LUSEDOU/csqlc/proto"
	"google.golang.org/protobuf/proto"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <sql-file>\n", os.Args[0])
		os.Exit(1)
	}

	catalog, err := parseSQL(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	data, err := proto.Marshal(catalog)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error marshaling: %v\n", err)
		os.Exit(1)
	}

	os.Stdout.Write(data)
}

func parseSQL(filename string) (*pb.Catalog, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	catalog := &pb.Catalog{}

	// Parse implementation goes here
	query := parseQuery(file)
	catalog.Queries = append(catalog.Queries, query)

	return catalog, nil
}

type metaType int

const (
	metaUnknown metaType = iota
	metaQueryName
	metaQueryVersion
	metaQueryAuthor
)


type meta struct{
	Type string
	Value string
	Value2 string
}

// Regex needs to compile the following metadata comments:
// -- @enable_experimental
// -- @version: <version>
// -- @name: <name>
// -- @field: <field_name> <field_type>
// -- @filed: my_id db.int64
// -- @param: <param_name> <param_type>, <param_name> <param_type>
// -- @unknown: <unknown_value>

func addMeta(line string) ([]meta, error) {
}

// Return the metadata and list of queries
func parseFile(file *os.File) (*pb.Meta, []*pb.Query, error) {
	scanner := bufio.NewScanner(file)
	var queries []*pb.Query
	meta := &pb.Meta{}

	// Regex patterns
	reComment := regexp.MustCompile(`--\s*(\w+):\s*(.*)`)
	reQuery := regexp.MustCompile(`(?i)^\s*(SELECT|INSERT|UPDATE|DELETE|CREATE|DROP|ALTER)\b`)

	for scanner.Scan() {
		line := scanner.Text()
		if matches := reComment.FindStringSubmatch(line); matches != nil {
			key, value := strings.ToLower(matches[1]), matches[2]
			switch key {
			case "name":
				meta.Name = value
			case "version":
				meta.Version = value
			case "author":
				meta.Author = value
			case "description":
				meta.Description = value
			}
		} else if reQuery.MatchString(line) {
			queryText := line
			for scanner.Scan() {
				nextLine := scanner.Text()
				if strings.TrimSpace(nextLine) == "" {
					break
				}
				queryText += "\n" + nextLine
			}
			query := &pb.Query{Sql: queryText}
			queries = append(queries, query)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, nil, err
	}

	return meta, queries, nil
}
