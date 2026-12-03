
package main

import "fmt"

func ubahNilai(x *int) {
	*x = 100
}

func main() {
	// 1. Deklarasi variabel dan pointer
	angka := 10
	ptr := &angka

	fmt.Println("Nilai angka:", angka)
	fmt.Println("Alamat angka:", &angka)
	fmt.Println("Alamat pointer:", ptr)

	// 2. Mengakses nilai melalui pointer
	fmt.Println("Nilai melalui pointer:", *ptr)

	// 3. Mengubah nilai menggunakan pointer
	ubahNilai(&angka)
	fmt.Println("Nilai setelah diubah:", angka)

	// 4. Menggunakan new
	data := new(int)
	*data = 50

	fmt.Println("Nilai dari new:", *data)
}
