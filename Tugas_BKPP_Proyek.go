package main

import "fmt"

func main() {
	var saldo, pemasukan, kalipemasukan, pengeluaran, hargapengeluaran, kalipengeluaran, sisasaldo int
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
		sisasaldo = saldo - hargapengeluaran
		fmt.Println("pembayaran terkonfirmasi")
		fmt.Println("Rp", sisasaldo)
	} else {
		fmt.Println("pembayaran dibatalkan")
		fmt.Println("Rp", saldo)
	}
}