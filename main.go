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
		password, kategori string
		karakter           rune
		skor               int
		adaBesar           bool
		adaKecil           bool
		adaAngka           bool
		adaSimbol          bool
		panjangCukup       bool
		adaSpasi           bool
		selesai            bool
	)
	selesai = false
	for !selesai {
		fmt.Print("Masukkan password (min. 8 karakter, tanpa spasi): ")
		line, err := reader.ReadString('\n')
		if err != nil && len(line) == 0 {
			fmt.Println("\nInput berakhir. Program dihentikan.")
			return
		}
		password = strings.TrimRight(line, "\r\n")

		skor = 0
		adaBesar = false
		adaKecil = false
		adaAngka = false
		adaSimbol = false
		adaSpasi = false
		panjangCukup = false

		runes := []rune(password)

		i := 0
		for i < len(runes) {
			if runes[i] == ' ' {
				adaSpasi = true
			}
			i++
		}

		if adaSpasi {
			fmt.Println("Password tidak boleh mengandung spasi. Coba lagi.")
		} else {
			// Kriteria 1: panjang harus minimal 8 karakter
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
			fmt.Println("Panjang minimal 8 karakter :", panjangCukup)
			fmt.Println("Huruf besar                :", adaBesar)
			fmt.Println("Huruf kecil                :", adaKecil)
			fmt.Println("Angka                      :", adaAngka)
			fmt.Println("Simbol                     :", adaSimbol)
			fmt.Printf("Skor                       : %d / 100\n", skor)
			fmt.Println("Kategori                   :", kategori)

			if kategori == "Sangat Kuat" {
				selesai = true
				fmt.Println("Password sudah Sangat Kuat. Selesai.")
			} else {
				fmt.Println("Belum Sangat Kuat. Silakan masukkan password lain.")
			}
		}
	}
}