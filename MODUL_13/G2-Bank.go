package main

import "fmt"

func main() {
	var kode_transaksi, nominal, saldo_akhir, transaksi_sukses, total_biaya_admin int
	const saldo_awal int = 5000000
	const biaya_admin int = 2500

	saldo_akhir = saldo_awal
	transaksi_sukses = 0
	total_biaya_admin = 0
	for kode_transaksi != 5 {
		fmt.Scan(&kode_transaksi, &nominal)
		switch kode_transaksi {
		case 1:
			fmt.Println("Cek tunai berhasil")

		case 2:
			if saldo_akhir >= nominal {
				fmt.Println("Tarik tunai berhasil")
				transaksi_sukses += 1
				total_biaya_admin += biaya_admin
				saldo_akhir -= (nominal + biaya_admin)
			} else {
				fmt.Println("Saldo tidak mencukupi")
			}
			
		case 3:
			fmt.Println("Setor tunai berhasil")
			transaksi_sukses += 1
			saldo_akhir += nominal

		case 4:
			if saldo_akhir >= nominal {
				fmt.Println("Transfer berhasil")
				transaksi_sukses += 1
				total_biaya_admin += biaya_admin
				saldo_akhir -= (nominal + biaya_admin)
			} else {
				fmt.Println("Saldo tidak mencukupi")
			}
		}
	}
	fmt.Printf("Saldo akhir: %d\n", saldo_akhir)
	fmt.Printf("Transaksi berhasil: %d\n", transaksi_sukses)
	fmt.Printf("Biaya administrasi: %d", total_biaya_admin)
}
