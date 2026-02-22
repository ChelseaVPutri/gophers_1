package cashier

import "fmt"

func Cashier() {
	var harga int
	var uang_pembeli int

	fmt.Print("harga barang: ")
	fmt.Scan(&harga)
	fmt.Print("uang pembeli: ")
	fmt.Scan(&uang_pembeli)

	if uang_pembeli < harga {
		fmt.Println("[SISTEM]: Transaksi ditolak! Uang kurang", harga-uang_pembeli)
	} else if harga <= uang_pembeli {
		fmt.Println("[SISTEM]: Transaksi berhasil! Kembalian", uang_pembeli-harga)
	} else {
		fmt.Println("Transaksi gagal! Coba lagi")
	}
}
