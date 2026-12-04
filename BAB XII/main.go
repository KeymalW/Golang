
package main

import "fmt"

// 1. Membuat struct
type Mahasiswa struct {
	Nama string
	Umur int
}

// 2. Method sederhana
func (m Mahasiswa) Perkenalan() {
	fmt.Println("Halo, nama saya", m.Nama)
	fmt.Println("Umur saya", m.Umur)
}

// 3. Method dengan return value
func (m Mahasiswa) TahunLahir(tahunSekarang int) int {
	return tahunSekarang - m.Umur
}

// 4. Value receiver
func (m Mahasiswa) UbahNamaBaru(nama string) {
	m.Nama = nama
}

// 5. Pointer receiver
func (m *Mahasiswa) UbahNama(nama string) {
	m.Nama = nama
}

func main() {
	mhs := Mahasiswa{
		Nama: "Keymal",
		Umur: 18,
	}

	fmt.Println("=== METHOD SEDERHANA ===")
	mhs.Perkenalan()

	fmt.Println("\n=== METHOD RETURN VALUE ===")
	tahunLahir := mhs.TahunLahir(2026)
	fmt.Println("Perkiraan tahun lahir:", tahunLahir)

	fmt.Println("\n=== VALUE RECEIVER ===")
	mhs.UbahNamaBaru("Kyle")
	fmt.Println("Nama setelah value receiver:", mhs.Nama)

	fmt.Println("\n=== POINTER RECEIVER ===")
	mhs.UbahNama("Wijaya")
	fmt.Println("Nama setelah pointer receiver:", mhs.Nama)
}
