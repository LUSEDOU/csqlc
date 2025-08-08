package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	gotmpl "github.com/LUSEDOU/csqlc/internal/template/go"
	pb "github.com/LUSEDOU/csqlc/proto"
	"google.golang.org/protobuf/proto"
)

var (
	help    = flag.Bool("help", false, "Display help message")
	version = flag.Bool("version", false, "Display version information")
	verbose = flag.Bool("verbose", false, "Enable verbose output")
)

const (
	versionString = "0.1.0"
)

func printOptions() {
	fmt.Fprintf(os.Stderr, "Usage: %s <file> [options]\n", os.Args[0])
	flag.PrintDefaults()
}

func main() {
	flag.Parse()

	if *help {
		printOptions()
		os.Exit(0)
	}

	if *version {
		fmt.Println("csqlc-go-writer version " + versionString)
		os.Exit(0)
	}

	args := flag.Args()
	var data []byte
	var err error

	fi, _ := os.Stdin.Stat()
	if (fi.Mode() & os.ModeCharDevice) == 0 {
		data, err = io.ReadAll(os.Stdin)

		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
			os.Exit(1)
		}
	} else if len(args) > 0 {
		data, err = os.ReadFile(args[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading file %s: %v\n", args[0], err)
			os.Exit(1)
		}
	} else {
		fmt.Fprintf(os.Stderr, "Error: No input data provided.\n")
		printOptions()
		os.Exit(1)
	}


	catalog := &pb.Catalog{}
	if err := proto.Unmarshal(data, catalog); err != nil {
		fmt.Fprintf(os.Stderr, "Error unmarshaling: %v\n", err)
		os.Exit(1)
	}

	tmpl := gotmpl.NewTemplate()

	if err := tmpl.Write(catalog, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing template: %v\n", err)
		os.Exit(1)
	}

}
