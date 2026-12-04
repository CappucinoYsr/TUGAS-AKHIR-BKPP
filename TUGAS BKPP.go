package main

import "fmt"

// Struct untuk menyimpan data pelamar
type Pelamar struct {
	Nama            string
	Pendidikan      string
	Pengalaman      int
	TesTertulis     float64
	TesKeterampilan float64
	Wawancara       float64
	NilaiAkhir      float64
	Status          string
}

// Fungsi konversi pendidikan menggunakan percabangan switch-case murni (tanpa library strings)
func konversiPendidikan(jenjang string) float64 {
	if jenjang == "S2" || jenjang == "s2" {
		return 100
	} else if jenjang == "S1" || jenjang == "s1" {
		return 90
	} else if jenjang == "D3" || jenjang == "d3" {
		return 75
	} else if jenjang == "SMA" || jenjang == "sma" || jenjang == "SMK" || jenjang == "smk" {
		return 60
	}
	return 0
}

// Fungsi konversi pengalaman kerja menggunakan percabangan if-else bertingkat
func konversiPengalaman(tahun int) float64 {
	if tahun >= 5 {
		return 100
	} else if tahun >= 3 {
		return 90
	} else if tahun >= 1 {
		return 75
	} else {
		return 60
	}
}

// Fungsi menghitung nilai akhir dengan pembobotan
func hitungNilaiAkhir(p Pelamar) float64 {
	skorPendidikan := konversiPendidikan(p.Pendidikan)
	skorPengalaman := konversiPengalaman(p.Pengalaman)

	nilaiAkhir := (skorPendidikan * 0.15) +
		(skorPengalaman * 0.20) +
		(p.TesTertulis * 0.20) +
		(p.TesKeterampilan * 0.25) +
		(p.Wawancara * 0.20)

	return nilaiAkhir
}

func main() {
	var jumlahPelamar int
	var lanjutInput string
	ambangBatas := 78.0

	lanjutInput = "y"

	// Menggunakan perulangan (while-style loop di Go) untuk mengontrol jalannya program
	for lanjutInput == "y" || lanjutInput == "Y" {
		fmt.Println("=== APLIKASI SIMULASI SELEKSI PENERIMAAN KARYAWAN BARU ===")
		fmt.Print("Masukkan jumlah pelamar yang ingin diseleksi: ")
		fmt.Scan(&jumlahPelamar)

		// Membuat slice berdasarkan jumlah pelamar yang diinput
		daftarPelamar := make([]Pelamar, jumlahPelamar)

		// Perulangan untuk menginput data setiap pelamar
		for i := 0; i < jumlahPelamar; i++ {
			fmt.Printf("\n--- Input Data Pelamar ke-%d ---\n", i+1)

			fmt.Print("Nama (gunakan underscore untuk spasi, cth: Andi_Pratama): ")
			fmt.Scan(&daftarPelamar[i].Nama)

			fmt.Print("Pendidikan Terakhir (SMA/SMK/D3/S1/S2): ")
			fmt.Scan(&daftarPelamar[i].Pendidikan)

			fmt.Print("Pengalaman Kerja (dalam tahun): ")
			fmt.Scan(&daftarPelamar[i].Pengalaman)

			fmt.Print("Nilai Tes Tertulis (0-100): ")
			fmt.Scan(&daftarPelamar[i].TesTertulis)

			fmt.Print("Nilai Tes Keterampilan (0-100): ")
			fmt.Scan(&daftarPelamar[i].TesKeterampilan)

			fmt.Print("Nilai Wawancara (0-100): ")
			fmt.Scan(&daftarPelamar[i].Wawancara)

			// Memproses perhitungan nilai akhir
			daftarPelamar[i].NilaiAkhir = hitungNilaiAkhir(daftarPelamar[i])

			// Percabangan untuk menentukan status kelulusan berdasarkan ambang batas
			if daftarPelamar[i].NilaiAkhir >= ambangBatas {
				daftarPelamar[i].Status = "LULUS"
			} else {
				daftarPelamar[i].Status = "TIDAK LULUS"
			}

			// Menampilkan hasil individu secara langsung
			fmt.Printf("\n[Hasil Evaluasi: %s]\n", daftarPelamar[i].Nama)
			fmt.Printf("Skor Akhir : %.2f\n", daftarPelamar[i].NilaiAkhir)
			fmt.Printf("Status     : %s\n", daftarPelamar[i].Status)
		}

		// Menampilkan rekapitulasi akhir seluruh pelamar
		fmt.Println("\n==========================================")
		fmt.Println("      REKAPITULASI KESELURUHAN SELEKSI")
		fmt.Println("==========================================")
		for i := 0; i < len(daftarPelamar); i++ {
			p := daftarPelamar[i]
			fmt.Printf("%d. %-15s | Pend: %-3s | Exp: %d thn | Skor: %.2f | Status: %s\n",
				i+1, p.Nama, p.Pendidikan, p.Pengalaman, p.NilaiAkhir, p.Status)
		}

		// Validasi perulangan program utama
		fmt.Print("\nApakah ingin mengulang simulasi dari awal? (y/n): ")
		fmt.Scan(&lanjutInput)
		fmt.Println()
	}

	fmt.Println("Program selesai. Terima kasih.")
}
