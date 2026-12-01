package main

import "fmt"

func main() {
	var huruf string

	fmt.Print("Masukkan kode huruf kendaraan (A/B/C/D): ")
	fmt.Scan(&huruf)

	switch huruf {
	case "A":
		fmt.Println("Mobil")
	case "B":
		fmt.Println("Motor")
	case "C":
		fmt.Println("Sepeda")
	case "D":
		fmt.Println("Bus")
	default:
		fmt.Println("Jenis Kendaraan Tidak Tersedia")
	}
}
