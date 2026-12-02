
package main

import "fmt"

func main() {
	

	// 1. Operator Aritmatika
	fmt.Println("=== OPERATOR ARITMATIKA ===")

	x := 10
	y := 3

	fmt.Println("Penjumlahan:", x+y)
	fmt.Println("Pengurangan:", x-y)
	fmt.Println("Perkalian:", x*y)
	fmt.Println("Pembagian:", x/y)
	fmt.Println("Modulus:", x%y)

	// 2. Operator Perbandingan
	fmt.Println("\n=== OPERATOR PERBANDINGAN ===")

	q := 5
	r := 7

	fmt.Println("Sama dengan:", q == r)
	fmt.Println("Tidak sama dengan:", q != r)
	fmt.Println("Lebih besar:", q > r)
	fmt.Println("Lebih kecil:", q < r)
	fmt.Println("Lebih besar atau sama:", q >= r)
	fmt.Println("Lebih kecil atau sama:", q <= r)

	// 3. Operator Logika
	fmt.Println("\n=== OPERATOR LOGIKA ===")

	aktif := true
	lulus := false

	fmt.Println("AND:", aktif && lulus)
	fmt.Println("OR:", aktif || lulus)
	fmt.Println("NOT:", !aktif)
}
