package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

type Item struct {
	id     int
	amount int
}

func getFileLines(fileName string) []string {
	file, err := os.Open(fileName)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	lines := make([]string, 0)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return lines
}

func makeInventory(lines []string) []Item {
	appearences := map[string]int{}
	for _, line := range lines {
		if _, ok := appearences[line]; !ok {
			appearences[line] = 0
		}

		appearences[line]++
	}

	items := make([]Item, 0)
	for idStr, count := range appearences {
		id, err := strconv.Atoi(idStr)
		if err != nil {
			log.Fatal(err)
		}

		items = append(items, Item{id, count})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].amount > items[j].amount
	})

	return items
}

func main() {
	lines := getFileLines("source_1.txt")
	items := makeInventory(lines)
	totalItemsOffset := len(items) - 1
	mostCommon := items[0].id
	leastCommon := items[totalItemsOffset].id

	for i := 1; i < 3; i++ {
		mostCommon *= items[i].id
		leastCommon *= items[totalItemsOffset-i].id
	}

	fmt.Printf("most common: %v, least common: %v", mostCommon, leastCommon)
}
