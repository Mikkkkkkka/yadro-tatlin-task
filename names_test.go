package main

import (
	"bufio"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestCountNames(t *testing.T) {
	t.Parallel()

	input := "Алёна\nМиша\nАлёна\nДима\n"

	got, err := CountNames(strings.NewReader(input))
	if err != nil {
		t.Fatalf("CountNames() error = %v", err)
	}

	want := map[string]int{
		"Алёна": 2,
		"Миша":  1,
		"Дима":  1,
	}

	if !mapsEqual(got, want) {
		t.Fatalf("CountNames() = %#v, want %#v", got, want)
	}
}

func TestCountNamesKeepsEmptyLines(t *testing.T) {
	t.Parallel()

	got, err := CountNames(strings.NewReader("Миша\n\nМиша\n"))
	if err != nil {
		t.Fatalf("CountNames() error = %v", err)
	}

	if got[""] != 1 {
		t.Fatalf("empty line count = %d, want 1", got[""])
	}

	if got["Миша"] != 2 {
		t.Fatalf("Миша count = %d, want 2", got["Миша"])
	}
}

func TestCountNamesLineTooLong(t *testing.T) {
	t.Parallel()

	longName := strings.Repeat("a", maxLineSize+1)
	_, err := CountNames(strings.NewReader(longName + "\n"))
	if err == nil {
		t.Fatal("CountNames() error = nil, want non-nil")
	}

	if !errors.Is(err, bufio.ErrTooLong) {
		t.Fatalf("CountNames() error = %v, want %v", err, bufio.ErrTooLong)
	}
}

func TestSortEntriesByFrequency(t *testing.T) {
	t.Parallel()

	counts := map[string]int{
		"Миша":  1,
		"Алёна": 2,
		"Дима":  1,
	}

	got, err := SortEntries(counts, "freq")
	if err != nil {
		t.Fatalf("SortEntries() error = %v", err)
	}

	want := []Entry{
		{Name: "Алёна", Count: 2},
		{Name: "Дима", Count: 1},
		{Name: "Миша", Count: 1},
	}

	if !slices.Equal(got, want) {
		t.Fatalf("SortEntries() = %#v, want %#v", got, want)
	}
}

func TestSortEntriesByName(t *testing.T) {
	t.Parallel()

	counts := map[string]int{
		"Миша":  1,
		"Алёна": 2,
		"Дима":  1,
	}

	got, err := SortEntries(counts, "name")
	if err != nil {
		t.Fatalf("SortEntries() error = %v", err)
	}

	want := []Entry{
		{Name: "Алёна", Count: 2},
		{Name: "Дима", Count: 1},
		{Name: "Миша", Count: 1},
	}

	if !slices.Equal(got, want) {
		t.Fatalf("SortEntries() = %#v, want %#v", got, want)
	}
}

func TestSortEntriesRejectsUnknownMode(t *testing.T) {
	t.Parallel()

	_, err := SortEntries(map[string]int{"Миша": 1}, "unknown")
	if err == nil {
		t.Fatal("SortEntries() error = nil, want non-nil")
	}
}

func mapsEqual(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}

	for key, av := range a {
		if bv, ok := b[key]; !ok || av != bv {
			return false
		}
	}

	return true
}
