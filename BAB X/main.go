
package main

import "fmt"

func main() {
	// 1. ARRAY
	fmt.Println("=== ARRAY ===")

	var angka [3]int = [3]int{10, 20, 30}

	fmt.Println("Isi array:", angka)
	fmt.Println("Elemen pertama:", angka[0])

	angka[1] = 50
	fmt.Println("Array setelah diubah:", angka)

	// 2. SLICE
	fmt.Println("\n=== SLICE ===")

	buah := []string{"Apel", "Mangga", "Jeruk"}

	fmt.Println("Isi slice:", buah)
	fmt.Println("Elemen pertama:", buah[0])

	buah = append(buah, "Pisang")
	fmt.Println("Setelah append:", buah)

	fmt.Println("Panjang slice:", len(buah))
	fmt.Println("Kapasitas slice:", cap(buah))

	// 3. MAP
	fmt.Println("\n=== MAP ===")

	mahasiswa := map[string]int{
		"Keymal":  90,
		"Andi":    85,
		"Budi":    80,
	}

	fmt.Println("Data mahasiswa:", mahasiswa)
	fmt.Println("Nilai Keymal:", mahasiswa["Keymal"])

	mahasiswa["Andi"] = 95
	mahasiswa["Dina"] = 88

	fmt.Println("Setelah diperbarui:", mahasiswa)

	delete(mahasiswa, "Budi")
	fmt.Println("Setelah menghapus Budi:", mahasiswa)

	// 4. PERULANGAN RANGE
	fmt.Println("\n=== RANGE ===")

	for nama, nilai := range mahasiswa {
		fmt.Println(nama, ":", nilai)
	}
}
