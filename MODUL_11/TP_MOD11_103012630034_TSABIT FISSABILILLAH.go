package main

import "fmt"

func jeniskendaraan() {
	var jenis, kendaraan string
	fmt.Scan(&jenis)
	switch jenis {
	case "A":
		kendaraan = "Mobil"
	case "B":
		kendaraan = "Motor"
	case "C":
		kendaraan = "Sepeda"
	case "D":
		kendaraan = "Bus"
	default:
		kendaraan = "Jenis kendaraan tidak tersedia"
	}
	fmt.Println(kendaraan)
}

func predikatnilai() {
	var n int
	var nilai string
	fmt.Scan(&n)
	switch {
	case n >= 85 && n <= 100:
		nilai = "A"
	case n >= 75 && n <= 84:
		nilai = "B"
	case n >= 65 && n <= 74:
		nilai = "C"
	case n >= 50 && n <= 64:
		nilai = "D"
	case n >= 0 && n <= 49:
		nilai = "E"
	}
	fmt.Println(nilai)
}

func main() {
	for i := 1; i <= 5; i++ {
		jeniskendaraan()
	}
	for i := 1; i <= 5; i++ {
		predikatnilai()
	}
}
