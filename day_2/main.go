package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

type travel struct {
	from string
	to   string
}

func getSecuence(filename string) string {
	bytes, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer bytes.Close()

	secuence := []string{}
	scanner := bufio.NewScanner(bytes)

	for scanner.Scan() {
		secuence = append(secuence, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return strings.Join(secuence, "")
}

func calculateDistances(waypoints string) map[travel]int {
	fullpath := waypoints + waypoints
	distances := make(map[travel]int)
	waypointsLength := len(waypoints)

	var from string
	var to string

	for i := range waypointsLength {
		from = string(waypoints[i])

		for j := range waypointsLength {
			to = string(fullpath[j+i])
			distance := travel{from, to}
			distanceReverse := travel{to, from}

			if from == to {
				distances[distance] = waypointsLength
				continue
			}

			if _, ok := distances[distance]; !ok {
				distances[distance] = j
			}

			if _, ok := distances[distanceReverse]; !ok {
				distances[distanceReverse] = waypointsLength - j
			}
		}
	}

	return distances
}

func main() {
	field := getSecuence("waypoints_pattern.txt")
	program := getSecuence("challenge_a.txt")
	distances := calculateDistances(field)
	journey := 0

	from := string(field[0])
	for i := range program {
		to := string(program[i])
		journey += distances[travel{from, to}]
		from = to
	}

	fmt.Printf("%d", journey)
}
