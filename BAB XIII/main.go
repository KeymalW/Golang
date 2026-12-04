
package main

import "fmt"

// 1. Membuat interface
type BisaBerjalan interface {
	Jalan()
}

// 2. Membuat struct Manusia
type Manusia struct {
	Nama string
}

// 3. Membuat struct Robot
type Robot struct {
	Kode string
}

// 4. Method untuk Manusia
func (m Manusia) Jalan() {
	fmt.Println(m.Nama, "sedang siap melawan")
}

// 5. Method untuk Robot
func (r Robot) Jalan() {
	fmt.Println("Robot", r.Kode, "menyerang kota")
}

// 6. Fungsi menggunakan interface
func Gerakkan(b BisaBerjalan) {
	b.Jalan()
}

// 7. Interface kosong
func CetakData(data interface{}) {
	fmt.Println("Data:", data)
}

func main() {
	manusia := Manusia{
		Nama: "Keymal",
	}

	robot := Robot{
		Kode: "Ambatron",
	}

	fmt.Println("=== MENGGUNAKAN INTERFACE ===")
	Gerakkan(manusia)
	Gerakkan(robot)

	fmt.Println("\n=== INTERFACE KOSONG ===")
	CetakData("Belajar Golang Bersama-sama")
	CetakData(99)
	CetakData(true)
}
