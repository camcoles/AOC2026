package main

import (
	"fmt"
	"bufio"
	"os"
	"log"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	//red 1 orange 2 yellow 3 blue 4 violet 5 green 6

	positions := map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}

	var count int
	lastChar := "r"

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		row := scanner.Text()

		for _, char := range row {
			currentChar := string(char)

			from, ok := positions[lastChar]
			to, ok1 := positions[currentChar]
				
			if ok && ok1 {
				distance := (to - from + 6) % 6
				if distance == 0 {
    			distance = 6
				}
				count += distance
			}
			lastChar = currentChar
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	
	if count != 0 {
		fmt.Println(count)
	}
}
