package main

import "fmt"

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func posToString(row, col int) string {
	return fmt.Sprintf("%c%d", 'a'+col, 8-row)
}

func oppositeColor(color string) string {
	if color == "white" {
		return "black"
	}
	return "white"
}
