package main

import "fmt"

const NMAX int = 100

type paketTravelling struct {
	namaPaket         string
	hotel             string
	kuliner           string
	wisata            string
	transportasi      string
	biayaHotel        int
	biayaKuliner      int
	biayaWisata       int
	biayaTransportasi int
	total             int
}

type tabPaket [NMAX]paketTravelling

func main() {
	var data tabPaket
	var jumlahData int
	var pilihan int
	var targetString string
	var targetInt, hasilCari int

	// isi data awal
	isiPaket(&data, &jumlahData)

	fmt.Println("=============================================")
	fmt.Println("    WELCOME TO PRIORITY BUDGET TRAVELLING    ")
	fmt.Println("=============================================")

	fmt.Println("This application helps users manage travel")
	fmt.Println("expenses efficiently and stay within budget.")
	fmt.Println("---------------------------------------------")

	for {
		fmt.Println("\n==================================================")
		fmt.Println("       APLIKASI MANAJEMEN PAKET TRAVELLING        ")
		fmt.Println("==================================================")
		fmt.Println("1. Lihat Semua Paket Travelling")
		fmt.Println("2. Tambah Paket Baru")
		fmt.Println("3. Hapus Paket")
		fmt.Println("4. Urutkan Paket berdasarkan Harga")
		fmt.Println("5. Urutkan Paket berdasarkan Nama")
		fmt.Println("6. Cari Paket berdasarkan Nama")
		fmt.Println("7. Cari Paket berdasarkan Total Harga")
		fmt.Println("8. Rekomendasi Budget")
		fmt.Println("9. Total Budget")
		fmt.Println("0. Keluar")
		fmt.Println("==================================================")
		fmt.Println("Pilih menu: ")

		fmt.Scan(&pilihan)

		if pilihan == 0 {
			fmt.Println("Terima kasih telah menggunakan aplikasi ini.")
			break
		}

		switch pilihan {

		case 1:
			fmt.Println("\n=== DAFTAR PAKET ===")

			if jumlahData == 0 {
				fmt.Println("DATA KOSONG")
			} else {
				for i := 0; i < jumlahData; i++ {
					fmt.Println("----------------------")
					fmt.Println("Nama:", data[i].namaPaket)
					fmt.Println("Hotel:", data[i].hotel)
					fmt.Println("Harga Hotel:", data[i].biayaHotel)
					fmt.Println("Kuliner:", data[i].kuliner)
					fmt.Println("Harga Kuliner:", data[i].biayaKuliner)
					fmt.Println("Wisata:", data[i].wisata)
					fmt.Println("Harga Wisata:", data[i].biayaWisata)
					fmt.Println("Transport:", data[i].transportasi)
					fmt.Println("Harga Transport:", data[i].biayaTransportasi)
					fmt.Println("Total:", data[i].total)
				}
			}

		case 2:
			fmt.Println("\n--- TAMBAH PAKET ---")
			tambahPaket(&data, &jumlahData)

		case 3:
			fmt.Println("\n--- HAPUS PAKET ---")
			deletePaket(&data, &jumlahData)

		case 4:
			fmt.Println("\n--- SORT HARGA ---")
			selectionSort(&data, jumlahData)
			fmt.Println("Berhasil diurutkan!")

		case 5:
			fmt.Println("\n--- SORT NAMA ---")
			insertionSort(&data, jumlahData)
			fmt.Println("Berhasil diurutkan!")

		case 6:
			fmt.Println("\n--- CARI NAMA ---")

			fmt.Scanln()

			fmt.Print("Masukkan nama paket: ")
			fmt.Scan(&targetString)

			hasilCari = seqSearch(&data, jumlahData, targetString)

			if hasilCari != -1 {
				fmt.Println("Ditemukan!")
				fmt.Println("Nama:", data[hasilCari].namaPaket)
				fmt.Println("Total:", data[hasilCari].total)
			} else {
				fmt.Println("Tidak ditemukan")
			}

		case 7:
			fmt.Println("\n--- CARI TOTAL ---")

			selectionSort(&data, jumlahData)
			fmt.Print("Masukkan total harga: ")
			fmt.Scan(&targetInt)

			hasilCari = binSearch(&data, jumlahData, targetInt)

			if hasilCari != -1 {
				fmt.Println("Ditemukan!")
				fmt.Println("Nama:", data[hasilCari].namaPaket)
				fmt.Println("Total:", data[hasilCari].total)

			} else {
				fmt.Println("Tidak ditemukan")
			}

		case 8:
			rekomendasiBudget(&data, jumlahData)

		case 9:
			totalBudget(&data, jumlahData)

		default:
			fmt.Println("Menu tidak valid!")
		}
	}
}

func hitungTotal(arr *tabPaket, i int) { //jadi ntar jumlahin semua biaya yang ada di paket
	arr[i].total = arr[i].biayaHotel + arr[i].biayaKuliner + arr[i].biayaWisata + arr[i].biayaTransportasi
}

func isiPaket(arr *tabPaket, n *int) {

	arr[0].namaPaket = "Pakethbdg"
	arr[0].hotel = "Hotel NEO"
	arr[0].biayaHotel = 500000
	arr[0].kuliner = "Batagor Riri, Tjap Ayam,"
	arr[0].biayaKuliner = 120000
	arr[0].wisata = "Tangkuban Perahu"
	arr[0].biayaWisata = 50000
	arr[0].transportasi = "Bus Damri"
	arr[0].biayaTransportasi = 80000
	hitungTotal(arr, 0)

	arr[1].namaPaket = "Paketsbdg"
	arr[1].hotel = "Hotel Zodiac"
	arr[1].biayaHotel = 800000
	arr[1].kuliner = "Ayam Jukut, Sate Begawan,"
	arr[1].biayaKuliner = 250000
	arr[1].wisata = "Sunan Ibu Ciwidey"
	arr[1].biayaWisata = 150000
	arr[1].transportasi = "Sewa Motor"
	arr[1].biayaTransportasi = 120000
	hitungTotal(arr, 1)

	arr[2].namaPaket = "Paketpbdg"
	arr[2].hotel = "Hotel Aston"
	arr[2].biayaHotel = 850000
	arr[2].kuliner = "Sop Burtok, Sate Saikoro,"
	arr[2].biayaKuliner = 200000
	arr[2].wisata = "Pangalengan"
	arr[2].biayaWisata = 100000
	arr[2].transportasi = "Sewa Mobil"
	arr[2].biayaTransportasi = 500000
	hitungTotal(arr, 2)

	arr[3].namaPaket = "Pakethjogja"
	arr[3].hotel = "Hotel New Atrium"
	arr[3].biayaHotel = 350000
	arr[3].kuliner = "Nasi Kucing, Garang Asem,"
	arr[3].biayaKuliner = 130000
	arr[3].wisata = "Malioboro"
	arr[3].biayaWisata = 0
	arr[3].transportasi = "Ojek Online"
	arr[3].biayaTransportasi = 80000
	hitungTotal(arr, 3)

	arr[4].namaPaket = "Paketsjogja"
	arr[4].hotel = "Jambuluwuk Boutique Hotel"
	arr[4].biayaHotel = 750000
	arr[4].kuliner = "Gudeg, Sate Klathak,"
	arr[4].biayaKuliner = 170000
	arr[4].wisata = "Candi Borobudur"
	arr[4].biayaWisata = 25000
	arr[4].transportasi = "Ojek Online"
	arr[4].biayaTransportasi = 150000
	hitungTotal(arr, 4)

	arr[5].namaPaket = "Paketpjogja"
	arr[5].hotel = "Grand Hotel De Djokja"
	arr[5].biayaHotel = 1500000
	arr[5].kuliner = "Iga bakar, Sate Ratu,"
	arr[5].biayaKuliner = 220000
	arr[5].wisata = "Pantai Midodaren"
	arr[5].biayaWisata = 200000
	arr[5].transportasi = "Sewa Mobil"
	arr[5].biayaTransportasi = 600000
	hitungTotal(arr, 5)

	arr[6].namaPaket = "Pakethbali"
	arr[6].hotel = "Bloo Bali Hotel"
	arr[6].biayaHotel = 450000
	arr[6].kuliner = "Nasi Tempong, Ayam Kremes,"
	arr[6].biayaKuliner = 100000
	arr[6].wisata = "Pantai Sekeh"
	arr[6].biayaWisata = 0
	arr[6].transportasi = "Ojek Online"
	arr[6].biayaTransportasi = 100000
	hitungTotal(arr, 6)

	arr[7].namaPaket = "Paketsbali"
	arr[7].hotel = "Tekuni Dua Hotel"
	arr[7].biayaHotel = 600000
	arr[7].kuliner = "Nasi Campur, Bakso,"
	arr[7].biayaKuliner = 170000
	arr[7].wisata = "Pantai Kuta"
	arr[7].biayaWisata = 50000
	arr[7].transportasi = "Sewa Motor"
	arr[7].biayaTransportasi = 150000
	hitungTotal(arr, 7)

	arr[8].namaPaket = "Paketpbali"
	arr[8].hotel = "The Westin Resort Nusa Dua"
	arr[8].biayaHotel = 1500000
	arr[8].kuliner = "Babi Guling, Ayam Betutu"
	arr[8].biayaKuliner = 200000
	arr[8].wisata = "Pantai Pandawa"
	arr[8].biayaWisata = 100000
	arr[8].transportasi = "Sewa Mobil"
	arr[8].biayaTransportasi = 500000
	hitungTotal(arr, 8)

	*n = 9
}

func seqSearch(arr *tabPaket, n int, target string) int { //bisa ga di urut dulu datanya
	for i := 0; i < n; i++ {
		if (*arr)[i].namaPaket == target {
			return i
		}
	}
	return -1
}

func binSearch(arr *tabPaket, n int, target int) int { //harus diurut dulu data nya
	var left, right, mid int
	left = 0
	right = n - 1
	for left <= right {
		mid = (left + right) / 2
		if arr[mid].total == target {
			return mid
		}
		if arr[mid].total < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return -1
}

func selectionSort(arr *tabPaket, n int) { //langsung cari data
	var idx int
	var temp paketTravelling

	for pass := 0; pass < n-1; pass++ {
		idx = pass
		for j := pass + 1; j < n; j++ {
			if arr[j].total < arr[idx].total {
				idx = j
			}
		}
		temp = arr[pass]
		arr[pass] = arr[idx]
		arr[idx] = temp
	}
}

func insertionSort(arr *tabPaket, n int) { //membandingkan
	var pass, j int
	var temp paketTravelling
	pass = 1

	for pass < n {
		temp = arr[pass]
		j = pass - 1
		for j >= 0 && temp.namaPaket < arr[j].namaPaket {
			arr[j+1] = arr[j]
			j--
		}
		arr[j+1] = temp
		pass++
	}
}

func tambahPaket(arr *tabPaket, n *int) {
	if *n >= NMAX {
		fmt.Println("Kapasitas paket sudah penuh!")
		return
	}

	var paketBaru paketTravelling

	fmt.Print("Masukkan nama paket: ")
	fmt.Scan(&paketBaru.namaPaket)

	fmt.Print("Masukkan nama hotel: ")
	fmt.Scan(&paketBaru.hotel)

	fmt.Print("Masukkan biaya hotel: ")
	fmt.Scan(&paketBaru.biayaHotel)

	fmt.Print("Masukkan nama kuliner: ")
	fmt.Scan(&paketBaru.kuliner)

	fmt.Print("Masukkan biaya kuliner: ")
	fmt.Scan(&paketBaru.biayaKuliner)

	fmt.Print("Masukkan nama wisata: ")
	fmt.Scan(&paketBaru.wisata)

	fmt.Print("Masukkan biaya wisata: ")
	fmt.Scan(&paketBaru.biayaWisata)

	fmt.Print("Masukkan nama transportasi: ")
	fmt.Scan(&paketBaru.transportasi)

	fmt.Print("Masukkan biaya transportasi: ")
	fmt.Scan(&paketBaru.biayaTransportasi)

	paketBaru.total = paketBaru.biayaHotel + paketBaru.biayaKuliner + paketBaru.biayaWisata + paketBaru.biayaTransportasi

	(*arr)[*n] = paketBaru
	*n++

	fmt.Println("Paket baru berhasil ditambahkan!")
}

func deletePaket(arr *tabPaket, n *int) {
	var cariPaket string
	var foundIndex int
	fmt.Print("Masukkan nama paket yang ingin dihapus: ")
	fmt.Scan(&cariPaket)

	foundIndex = seqSearch(arr, *n, cariPaket)

	if foundIndex != -1 {
		for i := foundIndex; i < *n-1; i++ {
			(*arr)[i] = (*arr)[i+1]
		}
		*n--
		fmt.Println("Paket berhasil dihapus!")
	} else {
		fmt.Println("Paket tidak ditemukan!")
	}
}

func rekomendasiBudget(arr *tabPaket, n int) {
	var budget, sisa int
	var foundKurang, foundLebih bool

	fmt.Print("Masukkan nominal budget Anda: ")
	fmt.Scan(&budget)

	fmt.Println("\n==================================================")
	fmt.Printf(" REKOMENDASI PAKET BERDASARKAN BUDGET Rp %d\n", budget)
	fmt.Println("==================================================")

	// sisa budget < 500.000
	fmt.Println("\n[ Kategori A: Sisa Budget Hemat (< Rp 500.000) ]")
	for i := 0; i < n; i++ {
		// Paket bisa dibeli jika total biaya <= budget yang dimiliki
		if arr[i].total <= budget {
			sisa = budget - arr[i].total
			if sisa < 500000 {
				fmt.Printf("- %s\n  Total Biaya: Rp %d (Sisa Budget: Rp %d)\n", arr[i].namaPaket, arr[i].total, sisa)
				foundKurang = true
			}
		}
	}
	if !foundKurang {
		fmt.Println("  (Tidak ada paket dengan sisa budget di bawah Rp 500.000)")
	}

	// Range sisa budget > 500.000
	fmt.Println("\n[ Kategori B: Sisa Budget Melimpah (> Rp 500.000) ]")
	for i := 0; i < n; i++ {
		if arr[i].total <= budget {
			sisa = budget - arr[i].total
			if sisa > 500000 {
				fmt.Printf("- %s\n  Total Biaya: Rp %d (Sisa Budget: Rp %d)\n", arr[i].namaPaket, arr[i].total, sisa)
				foundLebih = true
			}
		}
	}
	if !foundLebih {
		fmt.Println("  (Tidak ada paket dengan sisa budget di atas Rp 500.000)")
	}
	fmt.Println("==================================================")
}

func totalBudget(arr *tabPaket, n int) {
	var budget, totalBelanja, pilihan, jumlahPaket, idx int
	var lanjut string
	var keranjang [NMAX]int

	fmt.Print("Masukkan total nominal budget Anda saat ini: ")
	fmt.Scan(&budget)

	lanjut = "y"
	jumlahPaket = 0

	for lanjut == "y" || lanjut == "Y" {
		fmt.Println("--- PILIH PAKET YANG INGIN DIAMBIL ---")
		for i := 0; i < n; i++ {
			fmt.Printf("%d. %s (Harga: Rp %d)\n", i+1, arr[i].namaPaket, arr[i].total)
		}
		fmt.Print("Pilih nomor paket: ")
		fmt.Scan(&pilihan)

		idx = pilihan - 1
		if idx >= 0 && idx < n {
			keranjang[jumlahPaket] = idx
			totalBelanja += arr[idx].total
			jumlahPaket++
		} else {
			fmt.Println("Pilihan tidak valid!")
		}

		fmt.Print("Apakah ingin menambah paket lain ke rencana perjalanan? (y/n): ")
		fmt.Scan(&lanjut)
	}

	fmt.Println("==================================================")
	fmt.Println("             RINGKASAN TOTAL BUDGET               ")
	fmt.Println("==================================================")
	fmt.Println("Paket yang dipilih:")
	for i := 0; i < jumlahPaket; i++ {
		pkt := arr[keranjang[i]]
		fmt.Printf("- %s (Rp %d)\n", pkt.namaPaket, pkt.total)
	}
	fmt.Println("--------------------------------------------------")
	fmt.Printf("Nominal Budget Anda : Rp %d\n", budget)
	fmt.Printf("Total Biaya Paket   : Rp %d\n", totalBelanja)
	fmt.Println("--------------------------------------------------")

	if budget >= totalBelanja {
		sisa := budget - totalBelanja
		fmt.Printf("Status              : AMAN \n")
		fmt.Printf("Sisa Budget Anda    : Rp %d\n", sisa)
	} else {
		OVER := totalBelanja - budget
		fmt.Printf("Status              : BUDGET JEBOL! (Kurang Rp %d)\n", OVER)
		fmt.Println("Disarankan untuk mengurangi komponen biaya menggunakan fungsi penyesuaian biaya.")
	}
	fmt.Println("==================================================")
}
