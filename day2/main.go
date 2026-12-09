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


	//pt 2
	var newProgram []string
	//furthest position from itself other than itself:
	sequence := []string{"r", "v", "b", "g", "y", "o"}

	frequencies := make(map[string]int)

	if _, err := file.Seek(0, 0); err != nil {
		log.Fatal(err)
	}

	scanner2 := bufio.NewScanner(file)	

	for scanner2.Scan() {
		row := scanner2.Text()

		for _, char := range row {
			currentChar := string(char)
			frequencies[currentChar]++
		}
	}
	
	// for x := 0; x < len(sequence); x++ {
	// 	for i := 0; i < frequencies[sequence[x]]; i++ {
	// 		newProgram = append(newProgram, sequence[x])
	// 	}
	// }
	// go told me its better to use range over int:
	for _, value := range sequence {
		for range frequencies[value] {
			newProgram = append(newProgram, value)
		}
	}

	var count2 int
	lastChar2 := "r"
	for _, char := range newProgram {
		currentChar := string(char)

		from, ok := positions[lastChar2]
		to, ok1 := positions[currentChar]
				
		if ok && ok1 {
			distance := (to - from + 6) % 6
			if distance == 0 {
    		distance = 6
			}
			count2 += distance
		}
		lastChar2 = currentChar
	}


	fmt.Println(count2)

	if err := scanner2.Err(); err != nil {
		log.Fatal(err)
	}

}
