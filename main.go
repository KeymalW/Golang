
package main // Mendeklarasikan paket utama

import "fmt" // Mengimpor paket fmt untuk menampilkan output

// Variable Global BAB IV
var versi string = "1.0.0"

func main() {
	// ==================================
	// STRUKTUR DASAR BAB II
	// ==================================

	// Fungsi utama yang dijalankan pertama kali
	fmt.Println("Hello, World!")

	// ==================================
	// TIPE DATA DASAR BAB III
	// ==================================

	// 1. Tipe Data Integer
	var usia int = 18
	fmt.Println("Usia:", usia)

	// 2. Tipe Data Float
	var tinggi float32 = 170.2
	fmt.Println("Tinggi:", tinggi)

	// 3. Tipe Data String
	var nama string = "Keymal"
	fmt.Println("Nama:", nama)

	// String Multi-baris
	pesan := `Halo,
Perkenalkan nama Saya Keymal, Saya asli Kalijati.`
	fmt.Println(pesan)

	// 4. Tipe Data Boolean
	var aktif bool = true
	fmt.Println("Aktif:", aktif)

	// 5. Deklarasi tanpa tipe data (Type Inference)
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

	// ==================================
	// VARIABLE BAB IV
	// ==================================

	// 1. Deklarasi menggunakan var
	var alamat string = "Kalijati"
	fmt.Println("Alamat:", alamat)

	// 2. Deklarasi tanpa memberikan tipe data
	var sekolah = "SMKN 2 Subang"
	fmt.Println("Sekolah:", sekolah)

	// 3. Short Variable Declaration
	hobi := "Programming"
	fmt.Println("Hobi:", hobi)

	// 4. Multiple Variable Declaration
	var a, b, c int = 10, 20, 30

	fmt.Println("Nilai A:", a)
	fmt.Println("Nilai B:", b)
	fmt.Println("Nilai C:", c)

	// Multiple Short Declaration
	negara, provinsi, kota := "Indonesia", "Jawa Barat", "Subang"

	fmt.Println("Negara:", negara)
	fmt.Println("Provinsi:", provinsi)
	fmt.Println("Kota:", kota)

	// 5. Mengubah Nilai Variable (Reassignment)
	var nilai int = 80
	fmt.Println("Nilai awal:", nilai)

	nilai = 95
	fmt.Println("Nilai setelah diubah:", nilai)

	// 6. Menggunakan Variable Global
	fmt.Println("Versi aplikasi:", versi)
}
