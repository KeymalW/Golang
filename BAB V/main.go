
package main

import "fmt"

func main() {
	

	// 1. Deklarasi Konstanta
	const phi = 3.14
	const aplikasi = "Belajar Golang"

	fmt.Println("Nilai Phi:", phi)
	fmt.Println("Nama Aplikasi:", aplikasi)

	// 2. Untyped Constant
	const angka = 10
	fmt.Println("Angka:", angka)

	// 3. Typed Constant
	const umurKonstan int = 18
	fmt.Println("Umur Konstan:", umurKonstan)

	// 4. Grup Konstanta
	const (
		satu = 1
		dua  = 2
		tiga = 3
	)

	fmt.Println("Konstanta Satu:", satu)
	fmt.Println("Konstanta Dua:", dua)
	fmt.Println("Konstanta Tiga:", tiga)

	// 5. Penggunaan iota
	const (
		A = iota
		B
		C
	)

	fmt.Println("Nilai A:", A)
	fmt.Println("Nilai B:", B)
	fmt.Println("Nilai C:", C)

	// 6. Contoh Konstanta
	const namaSekolah = "SMKN 2 Subang"
	const tahun = 2026

	fmt.Println("Nama Sekolah:", namaSekolah)
	fmt.Println("Tahun:", tahun)
}
