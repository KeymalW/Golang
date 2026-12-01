package main //untuk mendeklarasikan paket utama (main) yang akan dijalankan

import "fmt" //untuk mengimpor paket fmt yang dari Golang

func main() { //fungsi utama yang akan dijalankan saat program dijalankan
	fmt.Println("Hello, World!") //untuk mencetak teks "Hello, World!" ke layar

	// 1. Tipe Data Integer
	var usia int = 18
	fmt.Println("Usia:", usia)

	// 2. Tipe Data Float
	var tinggi float32 = 170.2
	fmt.Println("Tinggi:", tinggi)

	// 3. Tipe Data String
	var nama string = "Keymal"
	fmt.Println("Nama:", nama)

	// String multi-baris
	pesan := `Halo,
Perkenalkan nama Saya Keymal, Saya asli Kalijati.`
	fmt.Println(pesan)

	// 4. Tipe Data Boolean
	var aktif bool = true
	fmt.Println("Aktif:", aktif)

	// 5. Deklarasi tanpa tipe data
	namaBelajar := "Belajar Golang Dasar"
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
