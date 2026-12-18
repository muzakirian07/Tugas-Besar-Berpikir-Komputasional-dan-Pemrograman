package main

import "fmt"

func main() {
	var saldo, pemasukan, kalipemasukan, pengeluaran, hargapengeluaran, sisasaldo int
	saldo = 0
	fmt.Scanln(&kalipemasukan)
	for i := 1; i <= kalipemasukan; i++{
	fmt.Scanln(&pemasukan)
	saldo = saldo + pemasukan
	}
	fmt.Println(saldo)
	sisasaldo = saldo
	fmt.Scanln(&pengeluaran)
	for i := 1; i <= pengeluaran; i++{
		fmt.Scanln(&hargapengeluaran)
		sisasaldo = sisasaldo - hargapengeluaran
	}
	fmt.Println("Rp", sisasaldo)
}