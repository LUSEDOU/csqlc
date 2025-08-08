package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"

	"github.com/LUSEDOU/csqlc/internal/reader"
	"google.golang.org/protobuf/proto"
)

// Flags for the command line
var (
	verbose = flag.Bool("verbose", false, "Enable verbose output")
	help    = flag.Bool("help", false, "Display help message")
	version = flag.Bool("version", false, "Display version information")
)

const (
	// Version of the csqlc-go-reader
	versionString = "0.1.0"
)

func printOptions() {
	fmt.Fprintf(os.Stderr, `Usage: %s [options] <sql-file>
Options:
`, os.Args[0])
	flag.PrintDefaults()
}

func main() {
	flag.Parse()

	if *help {
		printOptions()
		os.Exit(0)
	}

	if *version {
		fmt.Println("csqlc-go-reader version " + versionString)
		os.Exit(0)
	}

	args := flag.Args()

	input := os.Stdin
	if len(args) > 0 {
		fileName := args[0]
		if *verbose {
			fmt.Println("Reading from file:", fileName)
		}
		input, err := os.Open(fileName)

		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening file %s: %v\n", fileName, err)
			os.Exit(1)
		}
		defer input.Close()
	}

	// Initialize the SQL parser
	if *verbose {
		fmt.Println("Initializing SQL parser...")
	}

	p := reader.NewSQLParser()

	scanner := bufio.NewScanner(input)

	catalog, err := p.ParseQuery(scanner)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing SQL: %v\n", err)
		os.Exit(1)
	}
	if *verbose {
		fmt.Println("Parsed catalog:", catalog)
	}

	data, err := proto.Marshal(catalog)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error marshaling: %v\n", err)
		os.Exit(1)
	}

	os.Stdout.Write(data)
}
