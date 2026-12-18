package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	const (
		PANJANG_MIN = 8
		BOBOT       = 20
	)

	var (
		password, kategori                 string
		karakter                           rune
		skor, i                            int
		totalSkor, jumlahPercobaan         int
		persentase, rataRata               float64
		adaBesar, adaKecil, adaAngka       bool
		adaSimbol, panjangCukup, adaSpasi  bool
		selesai                            bool
	)

	reader := bufio.NewReader(os.Stdin)

	selesai = false
	totalSkor = 0
	jumlahPercobaan = 0

	for {
		fmt.Print("Masukkan password (min. 8 karakter, tanpa spasi): ")
		line, _ := reader.ReadString('\n')
		password = strings.TrimRight(line, "\r\n")

		// reset penanda
		skor = 0
		adaBesar = false
		adaKecil = false
		adaAngka = false
		adaSimbol = false
		adaSpasi = false
		panjangCukup = false

		runes := []rune(password)

		// cek spasi
		i = 0
		for i < len(runes) {
			if runes[i] == ' ' {
				adaSpasi = true
			}
			i = i + 1
		}

		if adaSpasi {
			fmt.Println("Password tidak boleh mengandung spasi. Coba lagi.")
		} else {
			// kriteria 1: panjang minimal 8 karakter
			if len(runes) >= PANJANG_MIN {
				panjangCukup = true
				skor = skor + BOBOT
			}

			// kriteria 2-5: jenis karakter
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
				i = i + 1
			}

			if adaBesar {
				skor = skor + BOBOT
			}
			if adaKecil {
				skor = skor + BOBOT
			}
			if adaAngka {
				skor = skor + BOBOT
			}
			if adaSimbol {
				skor = skor + BOBOT
			}

			// hitung nilai desimal (float)
			persentase = float64(skor) / 100 * 100
			totalSkor = totalSkor + skor
			jumlahPercobaan = jumlahPercobaan + 1
			rataRata = float64(totalSkor) / float64(jumlahPercobaan)

			// kategori: 5 tingkat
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

			// tampilkan hasil
			fmt.Println("Panjang minimal 8 karakter :", panjangCukup)
			fmt.Println("Huruf besar : ", adaBesar)
			fmt.Println("Huruf kecil : ", adaKecil)
			fmt.Println("Angka : ", adaAngka)
			fmt.Println("Simbol : ", adaSimbol)
			fmt.Println("Skor : ", skor, "/ 100")
			fmt.Println("Persentase Kekuatan : ", persentase, "%")
			fmt.Println("Rata-rata Skor Semua Percobaan : ", rataRata)
			fmt.Println("Kategori : ", kategori)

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
