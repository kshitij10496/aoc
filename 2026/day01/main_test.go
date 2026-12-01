package main

import (
	"os"
	"testing"
)

func TestParts(t *testing.T) {
	f, err := os.Open("test.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	counts, err := parse(f)
	if err != nil {
		t.Fatal(err)
	}

	if got, want := part1(counts), 186276; got != want {
		t.Errorf("part1() = %d, want %d", got, want)
	}
	if got, want := part2(counts), 193050; got != want {
		t.Errorf("part2() = %d, want %d", got, want)
	}
}
