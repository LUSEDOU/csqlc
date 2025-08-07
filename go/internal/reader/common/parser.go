package common

import (
	"regexp"
	"strings"
)

const metadataRegex = `^\s*-{2,}\s*@(\w+)(?::?\s*(.+))?$`

type Metadata struct {
	Type   string
	Values []string
}

type MetadataParser interface {
	ParseMetadata(line string) []Metadata
	IsMatch(line string) bool
}

type metadataParser struct {
	re *regexp.Regexp
}

func NewMetadataParser() MetadataParser {
	return &metadataParser{
		re: regexp.MustCompile(metadataRegex),
	}
}

func (m *metadataParser) IsMatch(line string) bool {
	// Check if the line matches the metadata regex.
	return m.re.MatchString(line)
}

// A single line could contain multiple metadata directives.
func (m *metadataParser) ParseMetadata(line string) []Metadata {
	// Compile the regex once for performance.
	match := m.re.FindStringSubmatch(line)

	var metadata []Metadata
	if len(match) < 2 {
		return metadata // No match found, return empty slice.
	}

	mtype := match[1]
	if match[2] == "" {
		// If no value is provided, we can treat it as an empty value.
		metadata = append(metadata, Metadata{Type: mtype, Values: []string{}})
		return metadata
	}

	// Split the values by comma and trim whitespace.
	for value := range strings.SplitSeq(match[2], ",") {
		if value == "" {
			metadata = append(metadata, Metadata{
				Type:   mtype,
				Values: []string{},
			})
		} else {
			values := strings.Split(strings.TrimSpace(value), " ")
			if len(values) == 1 && values[0] == "" {
				// If the value is just whitespace, treat it as an empty value.
				values = []string{}
			}

			metadata = append(metadata, Metadata{
				Type:   mtype,
				Values: values,
			})
		}
	}

	return metadata
}
