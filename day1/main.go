package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"sort"
)

type ValueCount struct {
	Value int
	Count int
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	var numbers []int
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		n, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Println("Skipping invalid line:", scanner.Text())
			continue
		}
		numbers = append(numbers, n)
	}

	var rankings []ValueCount
	for a := 0; a < len(numbers); a++ {
		alreadyChecked := false

		for _, item := range rankings {
			if item.Value == numbers[a] {
				alreadyChecked = true
				break
			}
		}

		if alreadyChecked {
			continue
		}

		item := ValueCount{Value: numbers[a], Count: 1}

		for j := a + 1; j < len(numbers); j++ {
			if numbers[j] == item.Value {
				item.Count++
			}
		}
		rankings = append(rankings, item)
	}

	var frequent1, frequent2, frequent3 int
	var leastFrequent1, leastFrequent2, leastFrequent3 int

	sort.Slice(rankings, func(i, j int) bool {
		return rankings[i].Count > rankings[j].Count
	})

		
	if len(rankings) > 0 {
		frequent1 = rankings[0].Value
	}
	if len(rankings) > 1 {
		frequent2 = rankings[1].Value
	}
	if len(rankings) > 2 {
		frequent3 = rankings[2].Value
	}
	
	leastFrequent1 = rankings[len(rankings)-1].Value
	leastFrequent2 = rankings[len(rankings)-2].Value
	leastFrequent3 = rankings[len(rankings)-3].Value

	//pt1
	fmt.Println(frequent1 * frequent2 * frequent3)

	//pt2
	fmt.Println(leastFrequent1 * leastFrequent2 *leastFrequent3)

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}
}
