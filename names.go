package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"sort"
)

const maxLineSize = 1024 * 1024

type Entry struct {
	Name  string
	Count int
}

func CountNames(r io.Reader) (map[string]int, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), maxLineSize)

	counts := make(map[string]int)
	for scanner.Scan() {
		counts[scanner.Text()]++
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan input: %w", err)
	}

	return counts, nil
}

func SortEntries(counts map[string]int, sortBy string) ([]Entry, error) {
	entries := make([]Entry, 0, len(counts))
	for name, count := range counts {
		entries = append(entries, Entry{
			Name:  name,
			Count: count,
		})
	}

	switch sortBy {
	case "freq":
		sort.Slice(entries, func(i, j int) bool {
			if entries[i].Count != entries[j].Count {
				return entries[i].Count > entries[j].Count
			}

			return entries[i].Name < entries[j].Name
		})
	case "name":
		sort.Slice(entries, func(i, j int) bool {
			if entries[i].Name != entries[j].Name {
				return entries[i].Name < entries[j].Name
			}

			return entries[i].Count > entries[j].Count
		})
	default:
		return nil, errors.New("unknown sort mode, use freq or name")
	}

	return entries, nil
}
