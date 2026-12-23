package main

import "fmt"

func tabungan(n int) int {
	// Basecase
	if n <= 0 {
		return 0
	}

	// Rekursif case
	if n%2 == 0 {
		return (2 * n) + tabungan(n-1)
	}
	return n + tabungan(n-1)
}

func main() {
	n := 7 
	total := tabungan (n)
	
	fmt.Printf("Jumlah hari (n): %d\n", n)
	fmt.Printf("Total koin tabungan dina: %d\n", total)
}