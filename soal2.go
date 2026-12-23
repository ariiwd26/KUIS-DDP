package main

import "fmt"

func totalToko(data [3]int) int {
	total := 0
	for j := 0; j < len(data); j++ {
		total += data[j]
	}
	return total
}

func main() {
	penjualan := [3][3]int{
		{5, 7, 6}
		{8, 4, 9}
		{3, 12, 5}
	
		
	