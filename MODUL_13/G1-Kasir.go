package main

import "fmt"

func main() {
	var status string
	var pendapatan, jumlah_barang, total_pendapatan, total_barang, transaksi int

	total_pendapatan = 0
	transaksi = 0
	for status != "T" {
		fmt.Scan(&pendapatan, &jumlah_barang)
		fmt.Scan(&status)
		total_pendapatan += pendapatan * jumlah_barang
		total_barang += jumlah_barang
		transaksi += 1
	}
	fmt.Printf("Total Pendapatan: %d\n", total_pendapatan)
	fmt.Printf("Jumlah Transaksi: %d\n", transaksi)
	fmt.Printf("Total Barang: %d", total_barang)
}
