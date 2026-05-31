package main

import "fmt"

const NMAX = 100

type pengeluaran struct {
	nomor    int
	kategori string
	deskripsi string
	biaya    int
}

type hotel struct {
	kota  string
	nama  string
	harga int
}

type transportasi struct {
	kota  string
	nama  string
	harga int
}

type kuliner struct {
	kota  	  string
	nama  	  string
	harga 	  int 
	deskripsi string
}

type wisata struct {
	kota  string
	nama  string
	harga int
}

type tabPengeluaran [NMAX]pengeluaran {
	var listHotel [NMAX]hotel
        {"kota": "Bandung", "Nama": "PTS Homestay Syariah",     "harga": 120000},
		{"kota": "Bandung", "Nama": "Nindya Biodistrict Hotel", "harga": 250000},
		{"kota": "Bandung", "Nama": "RedDoorz Apartment",       "harga": 300000},
		{"kota": "Bandung", "Nama": "Daily Inn", 				"harga": 380000},
		{"kota": "Bandung", "Nama": "Serela Hotel", 			"harga": 450000},
		{"kota": "Bandung", "Nama": "Hotel NEO",                "harga": 495000},
		{"kota": "Bandung", "Nama": "ARTOTEL Suites Aquilla",   "harga": 650000},
		{"kota": "Bandung", "Nama": "Grand Hotel Preanger",     "harga": 750000},
		{"kota": "Bandung", "Nama": "Bobocabin Cikole",         "harga": 830000},
		{"kota": "Bandung", "Nama": "The Luxton Hotel",         "harga": 1050000},
		{"kota": "Bandung", "Nama": "Swiss-Belresort Dago", 	"harga": 1300000},
		{"kota": "Bandung", "Nama": "Mason Pine Hotel", 		"harga": 1800000},
		{"kota": "Bandung", "Nama": "Bobocabin Sukawana",	    "harga": 2000000},
		{"kota": "Bandung", "Nama": "The Gaia", 				"harga": 2300000},

		{"kota": "Yogyakarta", "Nama": "Hotel O Jaya Kusuma", 	"harga": 47000},
		{"kota": "Yogyakarta", "Nama": "Asta Guesthouse", 		"harga": 50000},
		{"kota": "Yogyakarta", "Nama": "Glory Homestay", 		"harga": 120000},
		{"kota": "Yogyakarta", "Nama": "Balmoral House", 		"harga": 165000},
		{"kota": "Yogyakarta", "Nama": "99 Guesthouse", 		"harga": 220000},
		{"kota": "Yogyakarta", "Nama": "Grand Altuz", 			"harga": 485000},
		{"kota": "Yogyakarta", "Nama": "Swiss-Belexpress", 		"harga": 545000},
		{"kota": "Yogyakarta", "Nama": "Gaia Cosmo Hotel", 		"harga": 680000},
		{"kota": "Yogyakarta", "Nama": "Jambuluwuk Malioboro", 	"harga": 750000},
		{"kota": "Yogyakarta", "Nama": "Harper Malioboro", 		"harga": 825000},
		{"kota": "Yogyakarta", "Nama": "Malyabhara Hotel", 		"harga": 970000},
		{"kota": "Yogyakarta", "Nama": "eL Hotel Malioboro", 	"harga": 1100000},
		{"kota": "Yogyakarta", "Nama": "Hotel Tentrem", 		"harga": 2100000},
		{"kota": "Yogyakarta", "Nama": "Garrya Bianti", 		"harga": 3190000},

		{"kota": "Bali", "Nama": "Hotel O Ratu", 			"harga": 135000},
		{"kota": "Bali", "Nama": "Serela Kuta",		 		"harga": 170000},
		{"kota": "Bali", "Nama": "Sun Royal", 				"harga": 240000},
		{"kota": "Bali", "Nama": "The Alea Seminyak", 		"harga": 275000},
		{"kota": "Bali", "Nama": "Swiss-Belexpress",    	"harga": 365000},
		{"kota": "Bali", "Nama": "The Haven Seminyak",  	"harga": 450000},
		{"kota": "Bali", "Nama": "The Bandha Hotel", 		"harga": 520000},
		{"kota": "Bali", "Nama": "Ramada Encore",       	"harga": 580000},
		{"kota": "Bali", "Nama": "Bobocabin",           	"harga": 710000},
		{"kota": "Bali", "Nama": "Padma Resort",        	"harga": 3200000},
		{"kota": "Bali", "Nama": "The Sankara Beach", 		"harga": 3675000},
		{"kota": "Bali", "Nama": "Intercontinental Sanur", 	"harga": 4500000},
		{"kota": "Bali", "Nama": "The Ritz-Carlton", 		"harga": 7400000},
		{"kota": "Bali", "Nama": "The Legian Seminyak", 	"harga": 10000000},

		{"kota": "Lombok", "Nama": "Pullman Lombok", 			"harga": 1400000},
		{"kota": "Lombok", "Nama": "Tampah Hills", 		    	"harga": 9990000},
		{"kota": "Lombok", "Nama": "Villa Grazia", 		    	"harga": 3100000},
		{"kota": "Lombok", "Nama": "Hotel Tugu Lombok",     	"harga": 2500000},
		{"kota": "Lombok", "Nama": "Lombok Astoria", 	    	"harga": 500000},
		{"kota": "Lombok", "Nama": "Holiday Resort", 	    	"harga": 890000},
		{"kota": "Lombok", "Nama": "Svarga Resort", 	    	"harga": 560000},
		{"kota": "Lombok", "Nama": "Swiss-Belcourt", 	    	"harga": 680000},
		{"kota": "Lombok", "Nama": "HK Villa's", 		    	"harga": 780000},	
		{"kota": "Lombok", "Nama": "Slow Private Pool Villas", 	"harga": 3790000},
		{"kota": "Lombok", "Nama": "Sheraton Senggigi", 	    "harga": 1200000},


	var listTransportasi [NMAX]transportasi
	    
	var listKuliner [NMAX]kuliner

	var listWisata [NMAX]wisata
}



func main() {
	fmt.Println("=============================================")
	fmt.Println("    WELCOME TO PRIORITY BUDGET TRAVELLING    ")
	fmt.Println("=============================================")

	fmt.Println("This application helps users manage travel")
	fmt.Println("expenses efficiently and stay within budget.")

	fmt.Println("---------------------------------------------")

	fmt.Print("Masukkan kota tujuan travelling (Bandung/Yogyakarta/Bali/Lombok ): ")
	fmt.Scan(&kotaTujuan)
	
	fmt.Print("Masukkan jumlah orang: ")
	fmt.Scan(&jumlahOrang)

	fmt.Print("Masukkan jumlah hari: ")
	fmt.Scan(&jumlahHari)

	fmt.Print("Masukkan total budget: ")
	fmt.Scan(&totalBudget)

	
}

func menuUtama() {
	var pilihan int

	for {
		fmt.Println("=============== MENU UTAMA ===============")
		fmt.Println("1. Rekomendasi Travelling")
		fmt.Println("2. Referensi Travelling")
		fmt.Println("3. Kelola Budgeting")
		fmt.Println("4. Tips Hemat")
		fmt.Println("5. Keluar")
		fmt.Println("==========================================")

		fmt.Print("Pilih menu : ")
		fmt.Scan(&pilihan)

		switch pilihan {
		case pilihan == 1:	
			rekomendasiTravelling()
		case pilihan == 2:	
			ReferensiTravelling()
		case pilihan == 3:	
			KelolaBudgeting()
		case pilihan == 4:	
			TipsHemat()
		case pilihan == 5:
			return
			
			fmt.Println("Pilihan tidak valid. Silahkan pilih menu yang tersedia.")

		}
	}
}

func ReferensiTravellinh() {

	var pilihan int
	fmt.Println("========== MENU REFERENSI =========")
	fmt.Println("1.  |   List Hotel              |")
	fmt.Println("2.  |   List Kuliner            |")
	fmt.Println("3.  |   List Wisata             |")
	fmt.Println("4.  |   Kembali ke Menu Utama	 |")
	fmt.Println("====================================")
	fmt.Print("Pilih menu : ")
	fmt.Scan(&pilihan)

	switch pilihan {
		case pilihan == 1:
			listHotel()
		case pilihan == 2:
			listKuliner()
		case pilihan == 3:
			listWisata()
		case pilihan == 4:
			return
		
			fmt.Println("Pilihan tidak valid. Silahkan pilih menu yang tersedia.")
	}

}

func kelolaBudgeting() {
	var pilihan int
	fmt.Println("======== MENU BUDGETING =========")
	fmt.Println("1.  |   Tambah Pengeluaran      |")
	fmt.Println("2.  |   Tampilkan Pengeluaran   |")
	fmt.Println("3.  |   Cari Pengeluaran        |")
	fmt.Println("4.  |   Laporkan Pengeluaran    |")
	fmt.Println("5.  |   Kembali ke Menu Utama   |")
	fmt.Println("====================================")
	fmt.Print("Pilih menu : ")
	fmt.Scan(&pilihan)

	switch pilihan {
		case pilihan == 1:
			tambahPengeluaran()
		case pilihan == 2:
			tampilkanPengeluaran()
		case pilihan == 3:
			cariPengeluaran()
		case pilihan == 4:
			laporkanPengeluaran()
		case pilihan == 5:
			return

			fmt.Println("Pilihan tidak valid. Silahkan pilih menu yang tersedia.")
	}
}

func rekomendasiTravelling() {

	budgetPerorang := totalBudget / jumlahOrang

	fmt.Println("=============== REKOMENDASI TRAVELLING ===============")
	
	if budgetPerorang < = 1000000 {
		fmt.Println("Saran destinasi travelling untuk Anda adalah :")
		//menampilkan rekomendasi destinasi travelling untuk budget perorang <= 1 juta dengan tabel listHotel, listKuliner, listWisata
	} else if budgetPerorang < =  2000000 {
		fmt.Println("Saran destinasi travelling untuk Anda adalah :")
		//menampilkan rekomendasi destinasi travelling untuk budget perorang >= 2 juta dengan tabel listHotel, listKuliner, listWisata
	} else {
		fmt.Println("Saran destinasi travelling untuk Anda adalah :")
		//menampilkan rekomendasi destinasi travelling untuk budget perorang > 2 juta dengan tabel listHotel, listKuliner, listWisata

	}

	}
	 
	


func listHotel() {
	var i int

	fmt.Println()
	fmt.Println("================ LIST HOTEL =================")

	fmt.Println("+----+----------------------------+------------+")
	fmt.Println("| No | Nama Hotel                 | Harga      |")
	fmt.Println("+----+----------------------------+------------+")

	for i = 0; i < jumlahHotel; i++ {

		if listHotel[i].kota == kotaTujuan {

			fmt.Printf("| %-2d | %-26s | Rp%-8d |\n",
				i+1,
				listHotel[i].nama,
				listHotel[i].harga)
		}
	}

		fmt.Println("+----+----------------------------+------------+")
}

func listKuliner() {}

func listWisata() {}

func tambahPengeluaran() {}

func tampilkanPengeluaran() {
	var i int

	fmt.Println()
	fmt.Println("========== DATA PENGELUARAN ==========")

	fmt.Println("+----+--------------+---------------+-----------+")
	fmt.Println("| No | Kategori     | Deskripsi     | Biaya     |")
	fmt.Println("+----+--------------+---------------+-----------+")

	for i = 0; i < jumlahData; i++ {

		fmt.Printf("| %-2d | %-12s | %-13s | Rp%-7d |\n",
			dataPengeluaran[i].nomor,
			dataPengeluaran[i].kategori,
			dataPengeluaran[i].deskripsi,
			dataPengeluaran[i].biaya)
	}

	fmt.Println("+----+--------------+---------------+-----------+")
}


func cariPengeluaran() {}

func laporkanPengeluaran() {}

func tipsHemat() {}
