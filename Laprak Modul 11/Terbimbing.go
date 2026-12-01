package main

import "fmt"

func main3() {
	var kode, jumlah int
	var genre string
	var harga, total int

	// Menampilkan menu dan input
	fmt.Println("=== BIOSKOP ===")
	fmt.Println("1. Action")
	fmt.Println("2. Comedy")

	fmt.Print("Pilih Genre Film: ")
	fmt.Scan(&kode)

	fmt.Scan(&jumlah)

	// menentukan genre
	switch kode {
	case 1:
		genre = "Action"
		harga = 50000
	case 2:
		genre = "Comedy"
		harga = 40000
	default:
		fmt.Println("Pilihan tidak tersedia")
		return
	}
	if jumlah <= 0 {
		fmt.Println("Jumlah tiket tidak valid")
		return
	}
	total = harga * jumlah

	fmt.Println("\n=== DETAIL PEMESANAN ===")
	fmt.Println("Genre:", genre)
	fmt.Println("Harga:", harga)
	fmt.Println("Jumlah tiket:", jumlah)
	fmt.Println("Total pembayaran:", total)
}
