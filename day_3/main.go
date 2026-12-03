package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func getForestArrays(filename string) [][]string {
	bytes, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}

	forest := make([][]string, 0)
	scanner := bufio.NewScanner(bytes)

	for scanner.Scan() {
		forestRow := scanner.Text()
		forest = append(forest, strings.Split(forestRow, ""))
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return forest
}

type Pair struct {
	row    int
	first  int
	second int
}

func (p Pair) distance() int {
	return p.second - p.first
}

func getRowPairs(forestRow []string, rowIndx int) []Pair {
	indexes := make([]int, 0)
	for i, char := range forestRow {
		if char == "#" {
			indexes = append(indexes, i)
		}
	}

	if len(indexes) <= 1 {
		return nil
	}

	pairs := make([]Pair, 0)
	for i, indxA := range indexes {
		for j := i; j < len(indexes); j++ {
			indxB := indexes[j]
			if indxA != indxB {
				pairs = append(pairs, Pair{rowIndx, indxA, indxB})
			}
		}
	}

	return pairs
}

func getPairs(forest [][]string) []Pair {
	pairs := make([]Pair, 0)
	for i, row := range forest {
		pairs = append(pairs, getRowPairs(row, i)...)
	}

	return pairs
}

func hasColPairs(forest [][]string, pair Pair) bool {
	forestLeft := forest[pair.row:]
	rowToPair := pair.distance()

	if rowToPair >= len(forestLeft) {
		return false
	}

	return forestLeft[rowToPair][pair.first] == "#" && forestLeft[rowToPair][pair.second] == "#"
}

func main() {
	filename := os.Args[1]
	forest := getForestArrays(filename)
	treePairsInRows := getPairs(forest)
	treeSquares := 0

	for _, pair := range treePairsInRows {
		isSqare := hasColPairs(forest, pair)

		if isSqare {
			treeSquares++
		}

	}

	fmt.Printf("First part: %d", treeSquares)
}
