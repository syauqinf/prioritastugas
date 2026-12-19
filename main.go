package main

import "fmt"

const MAKS = 100 

type Tugas struct {
	Nama      string 
	Sisa      int   
	Bobot     int    
	Kesulitan int    
	Skor      int   
	Selesai   bool  
}

var data [MAKS]Tugas 
var jumlah int      

func bacaTeks() string {
	var teks string
	fmt.Scan(&teks)
	return teks
}


func ubahKeAngka(teks string) (int, bool) {
	if len(teks) == 0 || len(teks) > 9 { 
		return 0, false
	}
	mulai := 0
	if teks[0] == '-' {
		mulai = 1
		if len(teks) == 1 {
			return 0, false
		}
	}
	hasil := 0
	for i := mulai; i < len(teks); i++ { 
		if teks[i] < '0' || teks[i] > '9' { 
			return 0, false
		}
		hasil = hasil*10 + int(teks[i]-'0') 
	}
	if mulai == 1 {
		hasil = -hasil
	}
	return hasil, true
}


func mintaAngka(pesan string, min int, max int) int {
	for { 
		fmt.Print(pesan)
		angka, valid := ubahKeAngka(bacaTeks())
		if !valid { 
			fmt.Println("  Error: input harus berupa angka bulat.")
		} else if angka < min || angka > max { 
			fmt.Printf("  Error: nilai harus antara %d dan %d.\n", min, max)
		} else {
			return angka
		}
	}
}

func hitungSkor(sisa int, bobot int, kesulitan int) int {
	urgensi := 0
	if sisa < 10 {
		urgensi = 10 - sisa
	}
	return urgensi*2 + bobot + kesulitan
}

func tentukanLabel(skor int) string {
	if skor >= 20 { 
		return "Sangat mendesak"
	} else if skor >= 12 {
		return "Mendesak"
	}
	return "Santai"
}

func urutkan() {
	for i := 0; i < jumlah-1; i++ { 
		terbaik := i
		for j := i + 1; j < jumlah; j++ { 
			a, b := data[j], data[terbaik]
			if (a.Selesai == b.Selesai && a.Skor > b.Skor) || (!a.Selesai && b.Selesai) {
				terbaik = j
			}
		}
		temp := data[i] 
		data[i] = data[terbaik]
		data[terbaik] = temp
	}
}

func tampilDaftar() bool {
	if jumlah == 0 { 
		fmt.Println("  Daftar masih kosong.")
		return false
	}
	urutkan()
	fmt.Printf("\n  %-4s %-20s %-5s %-6s %-10s %-5s %s\n",
		"No", "Nama", "Sisa", "Bobot", "Kesulitan", "Skor", "Status")
	selesai := 0
	for i := 0; i < jumlah; i++ {
		status := tentukanLabel(data[i].Skor)
		if data[i].Selesai {
			status = "SELESAI"
			selesai++
		}
		fmt.Printf("  %-4d %-20s %-5d %-6d %-10d %-5d %s\n", i+1, data[i].Nama,
			data[i].Sisa, data[i].Bobot, data[i].Kesulitan, data[i].Skor, status)
	}
	persen := float64(selesai) / float64(jumlah) * 100 
	fmt.Printf("  Progres selesai: %.1f%%\n", persen)
	return true
}

func tambahData() {
	if jumlah >= MAKS {
		fmt.Println("  Error: data penuh, hapus data lama dulu.")
		return
	}
	var t Tugas
	fmt.Print("  Nama tugas (tanpa spasi, pakai _): ")
	t.Nama = bacaTeks()
	t.Sisa = mintaAngka("  Sisa hari (0-365): ", 0, 365) 
	t.Bobot = mintaAngka("  Bobot tugas (1-5): ", 1, 5)
	t.Kesulitan = mintaAngka("  Kesulitan (1-5): ", 1, 5)
	t.Skor = hitungSkor(t.Sisa, t.Bobot, t.Kesulitan)
	data[jumlah] = t 
	jumlah++
	fmt.Printf("  Data tersimpan. Skor = %d (%s)\n", t.Skor, tentukanLabel(t.Skor))
}

func tandaiSelesai() {
	if !tampilDaftar() {
		return 
	}
	nomor := mintaAngka("  Nomor yang diselesaikan: ", 1, jumlah)
	posisi := nomor - 1       
	if data[posisi].Selesai { 
		fmt.Println("  Tugas ini sudah ditandai selesai.")
	} else {
		data[posisi].Selesai = true
		fmt.Println("  Berhasil ditandai selesai.")
	}
}

func hapusData() {
	if !tampilDaftar() {
		return 
	}
	nomor := mintaAngka("  Nomor yang dihapus: ", 1, jumlah)
	posisi := nomor - 1
	for i := posisi; i < jumlah-1; i++ {
		data[i] = data[i+1]
	}
	jumlah--
	fmt.Println("  Data berhasil dihapus.")
}

func main() {
	pilih := -1
	for pilih != 0 { 
		fmt.Print("\n=== PENJADWAL PRIORITAS TUGAS ===\n" +
			"1. Tambah data\n2. Lihat daftar (urut prioritas)\n" +
			"3. Tandai selesai\n4. Hapus data\n0. Keluar\n")
		pilih = mintaAngka("Pilih menu: ", 0, 4) 
		switch pilih {                           
		case 1:
			tambahData()
		case 2:
			tampilDaftar()
		case 3:
			tandaiSelesai()
		case 4:
			hapusData()
		}
	}
	fmt.Println("Selesai. Semangat mengerjakan yang prioritas!")
}