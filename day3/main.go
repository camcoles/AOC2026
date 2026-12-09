package main

import(
	"fmt"
	"os"
	"bufio"
	"log"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	
	var grid [][]string
	for scanner.Scan() {
		row := scanner.Text()
		
		var gridRow []string
		for _,char  := range row {
			strChar := string(char)
			gridRow = append(gridRow, strChar)
		}
		grid = append(grid, gridRow)
	}

	var squareCount int

	//map each row
	for i := 0; i < len(grid); i++ {
		row := grid[i]

		//map characters in each row
		for x, pos := range row {
			if pos == "#" {
				//map rest of row
				for y := x+1; y < len(row); y++ {
					if row[y] == "#" {
						//check for row same distance from x as x is from y ...
						// before I was stupid and was couting rectangles as well
						targetRow := i + (y - x)
						if targetRow < len(grid) {
							if grid[targetRow][x] == "#" && grid[targetRow][y] == "#" {
								squareCount++
							}
						}
					}
				} 
			}
		}
	}


	fmt.Println(squareCount)

	//pt 2

	//check for rotated squares by checking for point b for each column/ row
	// after point a whilst point b is not more rows down than

	var rotatedSquareCount int
	
	for i := 0; i < len(grid); i++ {
		row := grid[i]

		for x, pos := range row {
			if pos == "#" {
				//check subsequent columns for each row whilst col index is equal to or...
				// less than lenth of rows after i AND row index is equal to or less than...
				// x-1 (columns before x)
				for j := i+1; j < len(grid); j++ {
					nextRow := grid[j]
					//rows is less than cols before x
					if j-i <= x {
						for y := x+1; y < len(nextRow); y++ {
							//col is less than length of remaing rows
							if grid[j][y] == "#" {
								cRow := i + (y - x)
								cCol := x - (j - i)
								dRow := j + (y - x)
								dCol := y - (j - i)	
									
								if dRow < len(grid) {
									if grid[cRow][cCol] == "#" && grid[dRow][dCol] == "#" {
										rotatedSquareCount++
									}
								}
							}
						}
					}
				} 
			}
		}
	}
		
	fmt.Println(squareCount + rotatedSquareCount)
							

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	
}
