
package main

import "fmt"

// 1. Membuat struct
type Mahasiswa struct {
	Nama  string
	Umur  int
	Aktif bool
}

// 2. Struct di dalam struct
type Alamat struct {
	Kota  string
	Jalan string
}

type Dosen struct {
	Nama   string
	Alamat Alamat
}

// 3. Fungsi untuk mengubah data struct
func ubahUmur(m *Mahasiswa) {
	m.Umur = 21
}

func main() {
	// 4. Membuat variabel dari struct
	var mhs1 Mahasiswa

	mhs1.Nama = "Keymal"
	mhs1.Umur = 19
	mhs1.Aktif = true

	fmt.Println("=== MAHASISWA 1 ===")
	fmt.Println("Nama:", mhs1.Nama)
	fmt.Println("Umur:", mhs1.Umur)
	fmt.Println("Aktif:", mhs1.Aktif)

	// 5. Struct literal
	mhs2 := Mahasiswa{
		Nama:  "Andi",
		Umur:  20,
		Aktif: false,
	}

	fmt.Println("\n=== MAHASISWA 2 ===")
	fmt.Println("Data:", mhs2)

	// 6. Struct di dalam struct
	dosen := Dosen{
		Nama: "Pak Budi",
		Alamat: Alamat{
			Kota:  "Bandung",
			Jalan: "Jl. Merdeka Coy",
		},
	}

	fmt.Println("\n=== DATA DOSEN ===")
	fmt.Println("Nama:", dosen.Nama)
	fmt.Println("Kota:", dosen.Alamat.Kota)
	fmt.Println("Jalan:", dosen.Alamat.Jalan)

	// 7. Pointer ke struct
	ubahUmur(&mhs1)

	fmt.Println("\n=== SETELAH DIUBAH ===")
	fmt.Println("Umur mahasiswa:", mhs1.Umur)
}
