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
}
