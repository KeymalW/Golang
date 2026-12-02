
package main

import "fmt"


// 1. Fungsi Tanpa Parameter dan Return
func sapa() {
	fmt.Println("Halo, selamat belajar Golang!")
}

// 2. Fungsi dengan Parameter
func halo(nama string) {
	fmt.Println("Halo", nama)
}

// 3. Fungsi dengan Beberapa Parameter
func tambah(a, b int) {
	fmt.Println("Hasil penjumlahan:", a+b)
}

// 4. Fungsi dengan Return Value
func kali(a, b int) int {
	return a * b
}

// 5. Fungsi dengan Multiple Return Value
func hitung(a, b int) (int, int) {
	return a + b, a * b
}

// 6. Fungsi dengan Named Return
func bagi(a, b int) (hasil int) {
	hasil = a / b
	return
}

func main() {
	// 1. Memanggil Fungsi Sederhana
	fmt.Println("=== FUNGSI SEDERHANA ===")
	sapa()

	// 2. Fungsi dengan Parameter
	fmt.Println("\n=== FUNGSI DENGAN PARAMETER ===")
	halo("Keymal")

	// 3. Fungsi dengan Beberapa Parameter
	fmt.Println("\n=== FUNGSI DENGAN BEBERAPA PARAMETER ===")
	tambah(10, 5)

	// 4. Fungsi dengan Return Value
	fmt.Println("\n=== FUNGSI DENGAN RETURN VALUE ===")
	hasilKali := kali(3, 4)
	fmt.Println("Hasil perkalian:", hasilKali)

	// 5. Multiple Return Value
	fmt.Println("\n=== MULTIPLE RETURN VALUE ===")
	jumlah, perkalian := hitung(2, 5)
	fmt.Println("Jumlah:", jumlah)
	fmt.Println("Perkalian:", perkalian)

	// 6. Named Return
	fmt.Println("\n=== NAMED RETURN ===")
	hasilBagi := bagi(20, 4)
	fmt.Println("Hasil pembagian:", hasilBagi)

	// 7. Function as Value
	fmt.Println("\n=== FUNCTION AS VALUE ===")
	f := func(nama string) {
		fmt.Println("Hai", nama)
	}

	f("Golang")
}
