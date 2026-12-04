package main

import (
	"bufio"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
)

func getFileLines(filename string) []string {
	bytes, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer bytes.Close()

	var lines []string
	scanner := bufio.NewScanner(bytes)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return lines
}

func getChars(line string) map[string]struct{} {
	chars := make(map[string]struct{})

	for i := range line {
		char := string(line[i])
		if char == "?" {
			continue
		}

		if _, ok := chars[char]; !ok {
			chars[char] = struct{}{}
		}

	}

	return chars
}

func getCodeIntruction(code string) string {
	codeUnits := getChars(code)

	switch len(codeUnits) {
	case 0:
		return "v"
	case 1:
		return slices.Collect(maps.Keys(codeUnits))[0]
	default:
		return ""

	}
}

func main() {
	filename := os.Args[1]
	codes := getFileLines(filename)

	fmt.Printf("%v\n", codes)
	for _, code := range codes {
		fmt.Printf("%v\n", getCodeIntruction(code))
	}
}
