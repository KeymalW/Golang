
package main

import "fmt"

func main() {
	// 1. Tipe Data Integer
	var usia int = 18
	fmt.Println("Usia:", usia)

	// 2. Tipe Data Float
	var tinggi float32 = 170.3
	fmt.Println("Tinggi:", tinggi)

	// 3. Tipe Data String
	var nama string = "Keymal"
	fmt.Println("Nama:", nama)

	// String multi-baris
	pesan := `Halo,
Perkenalkan nama Saya Keymal.`
	fmt.Println(pesan)

	// 4. Tipe Data Boolean
	var aktif bool = true
	fmt.Println("Aktif:", aktif)

	// 5. Deklarasi tanpa tipe data
	namaBelajar := "Belajar Ngoding Golang"
	umur := 20
	lulus := true

	fmt.Println("Nama belajar:", namaBelajar)
	fmt.Println("Umur:", umur)
	fmt.Println("Lulus:", lulus)

	// 6. Zero Value
	var angka int
	fmt.Println("Zero Value:", angka)

	// 7. Konversi Tipe Data
	var x int = 20
	var y float64 = float64(x)

	fmt.Println("Nilai X:", x)
	fmt.Println("Nilai Y:", y)
}
