
package main

import "fmt"

func main() {
	

	// 1. Struktur Kondisional IF, ELSE IF, ELSE
	fmt.Println("=== IF ELSE ===")

	nilai := 85

	if nilai >= 90 {
		fmt.Println("Nilai A")
	} else if nilai >= 80 {
		fmt.Println("Nilai B")
	} else {
		fmt.Println("Nilai C atau di bawahnya")
	}

	// 2. Struktur Pemilihan SWITCH
	fmt.Println("\n=== SWITCH ===")

	hari := "Senin"

	switch hari {
	case "Senin":
		fmt.Println("Awal minggu")
	case "Sabtu", "Minggu":
		fmt.Println("Weekend!")
	default:
		fmt.Println("Hari biasa")
	}

	// 3. Perulangan FOR Standar
	fmt.Println("\n=== FOR STANDAR ===")

	for i := 0; i < 5; i++ {
		fmt.Println("Perulangan ke:", i)
	}

	// 4. Perulangan FOR Tanpa Kondisi
	fmt.Println("\n=== FOR TANPA KONDISI ===")

	counter := 0

	for {
		fmt.Println("Counter:", counter)
		counter++

		if counter == 3 {
			break
		}
	}

	// 5. Perulangan Menggunakan RANGE
	fmt.Println("\n=== FOR RANGE ===")

	angka := []int{1, 2, 3, 4}

	for index, value := range angka {
		fmt.Println("Index:", index, "Value:", value)
	}

	// 6. RANGE Hanya Mengambil Nilai
	fmt.Println("\n=== RANGE VALUE ===")

	for _, value := range angka {
		fmt.Println("Angka:", value)
	}
}
