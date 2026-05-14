package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	sortBy := flag.String("sort", "freq", "sort order: freq or name")
	flag.Parse()

	if flag.NArg() != 1 {
		flag.CommandLine.SetOutput(os.Stderr)
		flag.Usage()
		os.Exit(2)
	}

	file, err := os.Open(flag.Arg(0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "open file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	counts, err := CountNames(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "count names: %v\n", err)
		os.Exit(1)
	}

	entries, err := SortEntries(counts, *sortBy)
	if err != nil {
		fmt.Fprintf(os.Stderr, "sort entries: %v\n", err)
		os.Exit(1)
	}

	for _, entry := range entries {
		fmt.Printf("%s:%d\n", entry.Name, entry.Count)
	}
}
