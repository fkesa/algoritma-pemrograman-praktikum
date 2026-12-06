package main

import "fmt"

func main() {
	const BATAS_DISKON int = 100000
	var harga, total, diskon, bayar, jumlah int
	
	fmt.Scan(&harga)

	total = 0
	jumlah = 0
	for harga != 0 {
		total = (total + harga)
		jumlah = (jumlah + 1)
		fmt.Scan(&harga)
	}

	diskon = 0
	if total >= BATAS_DISKON {
		diskon = (total / 10)
	}
	bayar = (total - diskon)
	fmt.Println(jumlah, total, bayar)
}
