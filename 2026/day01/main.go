package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
)

// topN is how many frequency ranks contribute to each answer.
const topN = 3

func main() {
	counts, err := parse(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	if len(counts) < topN {
		log.Fatalf("need at least %d distinct numbers, got %d", topN, len(counts))
	}
	fmt.Println("part 1:", part1(counts))
	fmt.Println("part 2:", part2(counts))
}

// parse reads one number per line and counts how often each occurs.
func parse(r io.Reader) (map[int]int, error) {
	counts := make(map[int]int)
	s := bufio.NewScanner(r)
	for s.Scan() {
		n, err := strconv.Atoi(s.Text())
		if err != nil {
			return nil, fmt.Errorf("parse number: %w", err)
		}
		// No need for an existence check as a missing value defaults to 0.
		counts[n]++
	}
	if err := s.Err(); err != nil {
		return nil, fmt.Errorf("read input: %w", err)
	}
	return counts, nil
}

// part1 multiplies the most common numbers, including any tied for last place.
// counts must hold at least topN numbers.
func part1(counts map[int]int) int {
	freqs := slices.Sorted(maps.Values(counts))
	cutoff := freqs[len(freqs)-topN]
	return product(counts, func(freq int) bool { return freq >= cutoff })
}

// part2 multiplies the least common numbers, including any tied for last place.
// counts must hold at least topN numbers.
func part2(counts map[int]int) int {
	freqs := slices.Sorted(maps.Values(counts))
	cutoff := freqs[topN-1]
	return product(counts, func(freq int) bool { return freq <= cutoff })
}

// product multiplies the numbers whose frequency satisfies keep.
func product(counts map[int]int, keep func(freq int) bool) int {
	res := 1
	for n, freq := range counts {
		if keep(freq) {
			res *= n
		}
	}
	return res
}
