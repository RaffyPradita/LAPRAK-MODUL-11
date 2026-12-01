package main

import "fmt"

func main2() {
	var n int

	fmt.Print("Masukkan Nilai Mahasiswa: ")
	fmt.Scan(&n)

	switch {
	case n >= 85 && n <= 100:
		fmt.Println("Predikat A")
	case n >= 75 && n < 85:
		fmt.Println("Predikat B")
	case n >= 65 && n < 75:
		fmt.Println("Predikat C")
	case n >= 50 && n < 65:
		fmt.Println("Predikat D")
	case n >= 0 && n < 50:
		fmt.Println("Predikat E")
	default:
		fmt.Println("Nilai Tidak Valid")
	}
}
