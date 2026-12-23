package main

import "fmt"

func rataRata(nilai [5]int) float64 {
	total := 0
	for i := 0; i < len(nilai); i++ {
		total += nilai[i]
	}
	return float64(total) / float64(len(nilai))
}

func jumlahRemedial(nilai [5]int) int {
	jumlah := 0
	for i := 0; i < len(nilai); i++ {
		if nilai[i] < 65 {
			jumlah++
		}
	}
	return jumlah
}

func main() {
	nilai := [5]int{70, 55, 80, 60, 92}

	fmt.Printf("Rata-rata nilai: %.2f\n", rataRata(nilai))
	fmt.Printf("Jumlah banyaknya mahasiswa remedial: %d\n", jumlahRemedial(nilai))
	fmt.Println("Daftar mahasiswa remedial (nilai < 65):")
	
	for i := 0; i < len(nilai); i++ {
		if nilai[i] < 65 {
			fmt.Printf("- Mahasiswa ke-%d: %d\n", i+1, nilai[i])
		}
	}
}



