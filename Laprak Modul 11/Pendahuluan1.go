package main

import "fmt"

func main1() {
	var angka int

	fmt.Print("Masukkan angka (1-7): ")
	fmt.Scan(&angka)

	switch angka {
	case 1:
		fmt.Println("Senin")
	case 2:
		fmt.Println("Selasa")
	case 3:
		fmt.Println("Rabu")
	case 4:
		fmt.Println("Kamis")
	case 5:
		fmt.Println("Jumat")
	case 6:
		fmt.Println("Sabtu")
	case 7:
		fmt.Println("Minggu")
	default:
		fmt.Println("Hari Tidak Valid")
	}
}
