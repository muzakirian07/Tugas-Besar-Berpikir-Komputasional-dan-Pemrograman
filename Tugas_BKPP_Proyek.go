package main

import "fmt"

func main() {

	var saldo int
	var pemasukan int
	var kalipemasukan int
	var pengeluaran int
	var hargapengeluaran int
	var kalipengeluaran int
	var sisasaldo int
	var namapengeluaran string
	var confirm bool

	saldo = 0

	fmt.Scanln(&kalipemasukan)
		for i := 1; i <= kalipemasukan; i++{
			fmt.Scanln(&pemasukan)
			saldo = saldo + pemasukan
			}
			fmt.Println("Rp", saldo)

	hargapengeluaran = 0

	fmt.Scanln(&kalipengeluaran)
		for i := 1; i <= kalipengeluaran; i++{
				fmt.Scanln(&hargapengeluaran)
				pengeluaran = pengeluaran + hargapengeluaran
			} 
		fmt.Println("Rp", pengeluaran)

	fmt.Scanln(&confirm)
		if confirm == true {
			if pengeluaran <= saldo {
			sisasaldo = saldo - pengeluaran
			fmt.Println("pembayaran terkonfirmasi")
			fmt.Println("Rp", sisasaldo)
			} else {
			fmt.Println("saldo tidak mencukupi pembayaran")
			}
		} else {
			fmt.Println("pembayaran dibatalkan")
		}
}