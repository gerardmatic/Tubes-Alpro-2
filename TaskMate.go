package main

import "fmt"

const NMAX = 100

type Tugas struct {
	Nama      string
	Jenis     string
	Kategori  string
	Kesulitan int
	Durasi    int
	Selesai   bool
}

type DaftarTugas struct {
	Data   [NMAX]Tugas
	Jumlah int
}

func tambahTugas(A *DaftarTugas) {
	if A.Jumlah >= NMAX {
		fmt.Println("Data penuh.")
		return
	}

	var t Tugas

	fmt.Print("Nama Tugas      : ")
	fmt.Scan(&t.Nama)

	t.Jenis = pilihJenisTugas()

	t.Kategori = pilihKategoriRuangan()

	fmt.Print("Kesulitan (1-5) : ")
	fmt.Scan(&t.Kesulitan)

	fmt.Print("Durasi (menit)  : ")
	fmt.Scan(&t.Durasi)

	t.Selesai = false

	A.Data[A.Jumlah] = t
	A.Jumlah++

	fmt.Println("Tugas berhasil ditambahkan.")
}

func tampilkanTugas(A DaftarTugas) {
	var i int

	if A.Jumlah == 0 {
		fmt.Println("Belum ada data.")
		return
	}

	for i = 0; i < A.Jumlah; i++ {

		fmt.Println("--------------------")
		fmt.Println("No Tugas     :", i+1)
		fmt.Println("Nama       :", A.Data[i].Nama)
		fmt.Println("Jenis      :", A.Data[i].Jenis)
		fmt.Println("Ruangan   :", A.Data[i].Kategori)
		fmt.Println("Kesulitan  :", A.Data[i].Kesulitan)
		fmt.Println("Durasi     :", A.Data[i].Durasi)

		if A.Data[i].Selesai {
			fmt.Println("Status     : Selesai")
		} else {
			fmt.Println("Status     : Belum")
		}
	}
}

func cariJenis(A DaftarTugas) {
	var jenis string
	var i int
	var ketemu bool

	fmt.Println("\n=== CARI BERDASARKAN JENIS TUGAS ===")

	jenis = pilihJenisTugas()

	ketemu = false

	for i = 0; i < A.Jumlah; i++ {

		if A.Data[i].Jenis == jenis {

			fmt.Println("--------------------")
			fmt.Println("No Tugas   :", i+1)
			fmt.Println("Nama       :", A.Data[i].Nama)
			fmt.Println("Jenis      :", A.Data[i].Jenis)
			fmt.Println("Kategori   :", A.Data[i].Kategori)
			fmt.Println("Kesulitan  :", A.Data[i].Kesulitan)
			fmt.Println("Durasi     :", A.Data[i].Durasi)

			if A.Data[i].Selesai {
				fmt.Println("Status     : Selesai")
			} else {
				fmt.Println("Status     : Belum")
			}

			ketemu = true
		}
	}

	if !ketemu {
		fmt.Println("Tidak ada tugas dengan jenis tersebut.")
	}
}

func cariKategori(A DaftarTugas) {
	var kategori string
	var i int
	var ketemu bool

	fmt.Println("\n=== CARI BERDASARKAN JENIS RUANGAN ===")

	kategori = pilihKategoriRuangan()

	ketemu = false

	for i = 0; i < A.Jumlah; i++ {

		if A.Data[i].Kategori == kategori {

			fmt.Println("--------------------")
			fmt.Println("No Tugas   :", i+1)
			fmt.Println("Nama       :", A.Data[i].Nama)
			fmt.Println("Jenis      :", A.Data[i].Jenis)
			fmt.Println("Kategori   :", A.Data[i].Kategori)
			fmt.Println("Kesulitan  :", A.Data[i].Kesulitan)
			fmt.Println("Durasi     :", A.Data[i].Durasi)

			if A.Data[i].Selesai {
				fmt.Println("Status     : Selesai")
			} else {
				fmt.Println("Status     : Belum")
			}

			ketemu = true
		}
	}

	if !ketemu {
		fmt.Println("Tidak ada tugas dengan jenis tersebut.")
	}
}

func ubahTugas(A *DaftarTugas) {
	var idx int

	tampilkanTugas(*A)

	fmt.Print("Nomor tugas yang diubah: ")
	fmt.Scan(&idx)

	idx--

	if idx < 0 || idx >= A.Jumlah {
		fmt.Println("Nomor tugas tidak valid.")
		return
	}

	fmt.Print("Nama Baru      : ")
	fmt.Scan(&A.Data[idx].Nama)

	A.Data[idx].Jenis = pilihJenisTugas()

	A.Data[idx].Kategori = pilihKategoriRuangan()

	fmt.Print("Kesulitan Baru : ")
	fmt.Scan(&A.Data[idx].Kesulitan)

	fmt.Print("Durasi Baru    : ")
	fmt.Scan(&A.Data[idx].Durasi)
}

func hapusTugas(A *DaftarTugas) {
	var idx, i int

	tampilkanTugas(*A)

	fmt.Print("Nomor tugas yang dihapus: ")
	fmt.Scan(&idx)

	idx--

	if idx < 0 || idx >= A.Jumlah {
		fmt.Println("Nomor tugas tidak valid.")
		return
	}

	for i = idx; i < A.Jumlah-1; i++ {
		A.Data[i] = A.Data[i+1]
	}

	A.Jumlah--

	fmt.Println("Data berhasil dihapus.")
}

func tandaiSelesai(A *DaftarTugas) {
	var idx int

	tampilkanTugas(*A)

	fmt.Print("Nomor tugas yang selesai: ")
	fmt.Scan(&idx)

	idx--

	if idx < 0 || idx >= A.Jumlah {
		fmt.Println("Nomor tugas tidak valid.")
		return
	}

	A.Data[idx].Selesai = true

	fmt.Println("Tugas ditandai selesai.")
}

func urutKesulitan(A *DaftarTugas) {
	var pass, i, idxMin int
	var temp Tugas

	for pass = 0; pass < A.Jumlah-1; pass++ {

		idxMin = pass

		for i = pass + 1; i < A.Jumlah; i++ {

			if A.Data[i].Kesulitan <
				A.Data[idxMin].Kesulitan {

				idxMin = i
			}
		}

		temp = A.Data[pass]
		A.Data[pass] = A.Data[idxMin]
		A.Data[idxMin] = temp
	}
}

func urutDurasi(A *DaftarTugas) {
	var pass, i int
	var temp Tugas

	for pass = 1; pass < A.Jumlah; pass++ {

		temp = A.Data[pass]
		i = pass

		for i > 0 &&
			temp.Durasi < A.Data[i-1].Durasi {

			A.Data[i] = A.Data[i-1]
			i--
		}

		A.Data[i] = temp
	}
}

func statistik(A DaftarTugas) {
	var i int
	var selesai int
	var totalDurasi int
	var rata float64

	for i = 0; i < A.Jumlah; i++ {

		if A.Data[i].Selesai {
			selesai++
			totalDurasi += A.Data[i].Durasi
		}
	}

	fmt.Println("Jumlah tugas selesai :", selesai)

	if selesai > 0 {
		rata = float64(totalDurasi) / float64(selesai)
		fmt.Printf("Rata-rata durasi tugas selesai : %.2f menit\n", rata)
	} else {
		fmt.Println("Rata-rata durasi tugas selesai : Belum ada tugas yang selesai")

	}
}

func pilihJenisTugas() string {
	var pilih int

	for {
		fmt.Println("Pilih Jenis Tugas")
		fmt.Println("1. Kebersihan")
		fmt.Println("2. Kerapihan")
		fmt.Println("3. Konsumsi")
		fmt.Println("4. Perawatan")
		fmt.Println("5. Pengasuhan")
		fmt.Println("6. Finansial")
		fmt.Print("Pilihan: ")
		fmt.Scan(&pilih)

		switch pilih {
		case 1:
			return "Kebersihan"
		case 2:
			return "Kerapihan"
		case 3:
			return "Konsumsi"
		case 4:
			return "Perawatan"
		case 5:
			return "Pengasuhan"
		case 6:
			return "Finansial"
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func pilihKategoriRuangan() string {
	var pilih int

	for {
		fmt.Println("Pilih Kategori Ruangan")
		fmt.Println("1. Ruang Keluarga")
		fmt.Println("2. Ruang Tidur")
		fmt.Println("3. Ruang Tamu")
		fmt.Println("4. Kamar Mandi")
		fmt.Println("5. Halaman Depan")
		fmt.Println("6. Halaman Belakang")
		fmt.Println("7. Dapur")
		fmt.Println("8. Garasi")
		fmt.Println("9. Ruang Makan")
		fmt.Println("10. Gudang")
		fmt.Println("11. Ruang Ibadah")
		fmt.Print("Pilihan: ")
		fmt.Scan(&pilih)

		switch pilih {
		case 1:
			return "RuangKeluarga"
		case 2:
			return "RuangTidur"
		case 3:
			return "RuangTamu"
		case 4:
			return "KamarMandi"
		case 5:
			return "HalamanDepan"
		case 6:
			return "HalamanBelakang"
		case 7:
			return "Dapur"
		case 8:
			return "Garasi"
		case 9:
			return "RuangMakan"
		case 10:
			return "Gudang"
		case 11:
			return "RuangIbadah"
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func menu() {
	fmt.Println()
	fmt.Println("=== TASKMATE ===")
	fmt.Println("1. Tambah Tugas")
	fmt.Println("2. Tampilkan / Cari Tugas")
	fmt.Println("3. Ubah Tugas")
	fmt.Println("4. Hapus Tugas")
	fmt.Println("5. Tandai Tugas Selesai")
	fmt.Println("6. Urutkan Tugas")
	fmt.Println("7. Statistik")
	fmt.Println("0. Keluar")
	fmt.Print("Pilih menu: ")
}

func main() {
	var data DaftarTugas
	var pilih int
	var sub int

	for {

		menu()
		fmt.Scan(&pilih)

		switch pilih {
		case 1:
			tambahTugas(&data)
		case 2:
			fmt.Println("1. Tampilkan Semua")
			fmt.Println("2. Cari Jenis")
			fmt.Println("3. Cari Kategori")
			fmt.Scan(&sub)

			if sub == 1 {
				tampilkanTugas(data)
			} else if sub == 2 {
				cariJenis(data)
			} else if sub == 3 {
				cariKategori(data)
			}
		case 3:
			ubahTugas(&data)
		case 4:
			hapusTugas(&data)
		case 5:
			tandaiSelesai(&data)
		case 6:
			fmt.Println("1. Urut Kesulitan")
			fmt.Println("2. Urut Durasi")
			fmt.Scan(&sub)

			if sub == 1 {
				urutKesulitan(&data)
			} else if sub == 2 {
				urutDurasi(&data)
			}
			fmt.Println("Data berhasil diurutkan.")
		case 7:
			statistik(data)
		case 0:
			fmt.Println("Terima kasih telah menggunakan TaskMate.")
			return
		default:
			fmt.Println("Menu tidak tersedia.")
		}
	}
}
