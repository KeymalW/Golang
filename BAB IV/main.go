
package main

import "fmt"

// Variable di luar fungsi (global)
var versi string = "1.0.0"

func main() {
	// 1. Deklarasi menggunakan var
	var nama string = "Keymal"
	var umur int = 19

	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)

	// 2. Deklarasi tanpa memberikan nilai
	var status bool
	fmt.Println("Status:", status)

	// 3. Type Inference
	var kota = "Subang"
	fmt.Println("Kota:", kota)

	// 4. Short Declaration
	judul := "Belajar Golang"
	nilai := 90

	fmt.Println("Judul:", judul)
	fmt.Println("Nilai:", nilai)

	// 5. Multiple Declaration
	var a, b, c int = 1, 2, 3
	fmt.Println("A:", a)
	fmt.Println("B:", b)
	fmt.Println("C:", c)

	// Multiple Short Declaration
	x, y, z := "A", "B", "C"
	fmt.Println("X:", x)
	fmt.Println("Y:", y)
	fmt.Println("Z:", z)

	// 6. Mengganti Nilai Variabel
	var jumlah int = 10
	fmt.Println("Jumlah awal:", jumlah)

	jumlah = 15
	fmt.Println("Jumlah setelah diubah:", jumlah)

	// 7. Menggunakan Variable Global
	fmt.Println("Versi aplikasi:", versi)
}
