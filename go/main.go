package main

import (
	"fmt"
	"regexp"
	"strings"
	// "github.com/LUSEDOU/csqlc/internal/reader/common"
)

func main() {
	fmt.Println("Hello, World!")

	reg := regexp.MustCompile(`^\s*-{2,}\s*@(\w+)(?::?\s*(.+))?$`)

	content := `
-- @enable_experimental
-- @version: 1.2.3

-- @name: GetUsers
-- @field: name string, age int, active bool
-- @param: office int 0
-- @error;
SELECT * FROM users WHERE office = @office
;
`

	lines := strings.SplitSeq(content, "\n")
	for  line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if reg.MatchString(line) {
			matches := reg.FindStringSubmatch(line)
			fmt.Printf("Matched line: %s with %v matches\n", line, len(matches))
			for i, match := range matches {
				if i == 0 {
					continue // Skip the full match
				}
				fmt.Printf("Match %d: %s\n", i, match)
			}
		} else {
			fmt.Println("Not a directive:", line)
		}
	}
}
