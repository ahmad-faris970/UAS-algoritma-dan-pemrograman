package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	Ukuran = 4 // jumlah baris dan kolom
	Menang = 4 // jumlah tanda berurutan untuk menang (maksimal sama dengan Ukuran)
)

// Papan berisi Ukuran x Ukuran kotak. Kotak kosong berisi spasi,
// kotak terisi berisi "X" atau "O".
type Papan [Ukuran * Ukuran]string

// buatGarisMenang membuat semua garis kemenangan secara otomatis:
// mendatar, menurun, dan dua arah diagonal.
func buatGarisMenang() [][]int {
	var garis [][]int
	arah := [][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}} // {geser baris, geser kolom}

	for b := 0; b < Ukuran; b++ {
		for k := 0; k < Ukuran; k++ {
			for _, a := range arah {
				akhirB := b + a[0]*(Menang-1)
				akhirK := k + a[1]*(Menang-1)
				if akhirB < 0 || akhirB >= Ukuran || akhirK < 0 || akhirK >= Ukuran {
					continue
				}
				g := make([]int, Menang)
				for i := 0; i < Menang; i++ {
					g[i] = (b+a[0]*i)*Ukuran + (k + a[1]*i)
				}
				garis = append(garis, g)
			}
		}
	}
	return garis
}

var garisMenang = buatGarisMenang()

func BaruPapan() Papan {
	var p Papan
	for i := range p {
		p[i] = " "
	}
	return p
}

// Tampil menggambar papan dengan nomor kolom di atas dan nomor baris di kiri.
func (p *Papan) Tampil() {
	judul := make([]string, Ukuran)
	pemisah := make([]string, Ukuran)
	for k := 0; k < Ukuran; k++ {
		judul[k] = fmt.Sprintf(" %d ", k+1)
		pemisah[k] = "---"
	}

	fmt.Println()
	fmt.Println("  " + strings.Join(judul, " "))
	for b := 0; b < Ukuran; b++ {
		sel := make([]string, Ukuran)
		for k := range sel {
			sel[k] = " " + p[b*Ukuran+k] + " "
		}
		fmt.Printf("%d %s\n", b+1, strings.Join(sel, "|"))
		if b < Ukuran-1 {
			fmt.Println("  " + strings.Join(pemisah, "+"))
		}
	}
	fmt.Println()
}

func (p *Papan) Kosong(i int) bool {
	return p[i] != "X" && p[i] != "O"
}

func (p *Papan) Penuh() bool {
	for i := range p {
		if p.Kosong(i) {
			return false
		}
	}
	return true
}

// Pemenang mengembalikan "X" atau "O" jika ada yang menang, atau "" jika belum.
func (p *Papan) Pemenang() string {
	for _, g := range garisMenang {
		if p.Kosong(g[0]) {
			continue
		}
		sama := true
		for _, idx := range g[1:] {
			if p[idx] != p[g[0]] {
				sama = false
				break
			}
		}
		if sama {
			return p[g[0]]
		}
	}
	return ""
}

func main() {
	pembaca := bufio.NewReader(os.Stdin)

	fmt.Printf("=== TIC TAC TOE %dx%d ===\n", Ukuran, Ukuran)
	fmt.Printf("Menangkan dengan %d tanda berurutan.\n", Menang)

	for {
		papan := BaruPapan()
		pemain := "X"

		for {
			papan.Tampil()
			fmt.Printf("Giliran %s. Masukkan baris dan kolom (contoh: 2 3): ", pemain)

			teks, err := pembaca.ReadString('\n')
			if err != nil {
				fmt.Println("\nInput ditutup.")
				return
			}

			bagian := strings.Fields(strings.ReplaceAll(teks, ",", " "))
			if len(bagian) != 2 {
				fmt.Println("Masukkan dua angka: baris lalu kolom, contoh: 2 3.")
				continue
			}

			baris, err1 := strconv.Atoi(bagian[0])
			kolom, err2 := strconv.Atoi(bagian[1])
			if err1 != nil || err2 != nil ||
				baris < 1 || baris > Ukuran || kolom < 1 || kolom > Ukuran {
				fmt.Printf("Baris dan kolom harus angka 1 sampai %d.\n", Ukuran)
				continue
			}

			idx := (baris-1)*Ukuran + (kolom - 1)
			if !papan.Kosong(idx) {
				fmt.Println("Kotak itu sudah terisi, pilih yang lain.")
				continue
			}

			papan[idx] = pemain

			if menang := papan.Pemenang(); menang != "" {
				papan.Tampil()
				fmt.Printf("Pemain %s menang!\n", menang)
				break
			}
			if papan.Penuh() {
				papan.Tampil()
				fmt.Println("Seri!")
				break
			}

			if pemain == "X" {
				pemain = "O"
			} else {
				pemain = "X"
			}
		}

		fmt.Print("Main lagi? (y/n): ")
		jawab, _ := pembaca.ReadString('\n')
		if strings.ToLower(strings.TrimSpace(jawab)) != "y" {
			fmt.Println("Terima kasih sudah bermain!")
			return
		}
	}
}
