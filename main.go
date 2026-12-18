package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const (
	PanjangMin = 8
	Bobot      = 20
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	var (
		password, kategori         string
		karakter                   rune
		skor, i                    int
		totalSkor, jumlahPercobaan int
		persentase, rataRata       float64
		adaBesar, adaKecil         bool
		adaAngka, adaSimbol        bool
		panjangCukup, adaSpasi     bool
		selesai                    bool
	)

	selesai = false
	totalSkor = 0
	jumlahPercobaan = 0

	for {
		fmt.Print("Masukkan password (min. 8 karakter, tanpa spasi): ")
		line, err := reader.ReadString('\n')
		if err != nil && len(line) == 0 {
			fmt.Println("\nInput berakhir. Program dihentikan.")
			return
		}

		// Baca satu baris penuh lalu buang newline (\r\n) di akhir
		password = strings.TrimRight(line, "\r\n")

		// Reset penanda
		skor = 0
		adaBesar = false
		adaKecil = false
		adaAngka = false
		adaSimbol = false
		adaSpasi = false
		panjangCukup = false

		runes := []rune(password)

		// Cek spasi
		i = 0
		for i < len(runes) {
			if runes[i] == ' ' {
				adaSpasi = true
			}
			i++
		}

		if adaSpasi {
			fmt.Println("Password tidak boleh mengandung spasi. Coba lagi.")
		} else {
			// Kriteria 1: panjang minimal 8 karakter
			if len(runes) >= PanjangMin {
				panjangCukup = true
				skor += Bobot
			}

			// Kriteria 2-5: jenis karakter
			i = 0
			for i < len(runes) {
				karakter = runes[i]
				if karakter >= 'A' && karakter <= 'Z' {
					adaBesar = true
				} else if karakter >= 'a' && karakter <= 'z' {
					adaKecil = true
				} else if karakter >= '0' && karakter <= '9' {
					adaAngka = true
				} else {
					adaSimbol = true
				}
				i++
			}

			if adaBesar {
				skor += Bobot
			}
			if adaKecil {
				skor += Bobot
			}
			if adaAngka {
				skor += Bobot
			}
			if adaSimbol {
				skor += Bobot
			}

			// Hitung nilai desimal (float64)
			persentase = float64(skor) / 100.0 * 100.0
			totalSkor += skor
			jumlahPercobaan++
			rataRata = float64(totalSkor) / float64(jumlahPercobaan)

			// Kategori: 5 tingkat
			if skor >= 81 {
				kategori = "Sangat Kuat"
			} else if skor >= 61 {
				kategori = "Kuat"
			} else if skor >= 41 {
				kategori = "Sedang"
			} else if skor >= 21 {
				kategori = "Lemah"
			} else {
				kategori = "Sangat Lemah"
			}

			// Tampilkan hasil
			fmt.Println("Panjang minimal 8 karakter :", panjangCukup)
			fmt.Println("Huruf besar                :", adaBesar)
			fmt.Println("Huruf kecil                :", adaKecil)
			fmt.Println("Angka                      :", adaAngka)
			fmt.Println("Simbol                     :", adaSimbol)
			fmt.Printf("Skor                       : %d / 100\n", skor)
			fmt.Printf("Persentase Kekuatan        : %.2f%%\n", persentase)
			fmt.Printf("Rata-rata Skor             : %.2f\n", rataRata)
			fmt.Println("Kategori                   :", kategori)

			if kategori == "Sangat Kuat" {
				selesai = true
				fmt.Println("Password sudah Sangat Kuat. Selesai.")
			} else {
				fmt.Println("Belum Sangat Kuat. Silakan masukkan password lain.")
			}
		}

		if selesai {
			break
		}
	}
}