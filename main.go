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
}
