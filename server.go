package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var genManusia string
var genSimpanse string

type Hasil struct {
	N          int    `json:"n"`
	Kasus      string `json:"kasus"`
	IteratifNs int64  `json:"iteratif_ns"`
	RekursifNs int64  `json:"rekursif_ns"`
	PanjangLCS int    `json:"panjang_lcs"`
}

func handler(w http.ResponseWriter, r *http.Request) {
	teks := r.URL.Query().Get("n")
	n, err := strconv.Atoi(teks)

	// Validasi ukuran input
	if err != nil || n < 1 || n > 10000 {
		http.Error(w, "n harus angka antara 1 hingga 10000", http.StatusBadRequest)
		return
	}

	// Validasi pilihan algoritma
	algoritma := r.URL.Query().Get("algoritma")

	if algoritma != "iteratif" &&
		algoritma != "rekursif" &&
		algoritma != "keduanya" {
		http.Error(w, "Algoritma tidak valid", http.StatusBadRequest)
		return
	}

	// Validasi panjang dataset
	if n > len(genManusia) || n > len(genSimpanse) {
		http.Error(w, "Ukuran input melebihi panjang sequence tersedia", http.StatusBadRequest)
		return
	}

	// Mengambil sequence sesuai ukuran input
	x := genManusia[:n]
	y := genSimpanse[:n]

	// Menentukan kasus pengujian
	kasus := r.URL.Query().Get("kasus")

	if kasus == "best" {
		y = genManusia[:n]

	} else if kasus == "worst" {
		x = strings.Repeat("A", n)
		y = strings.Repeat("C", n)
	}

	var waktuIter int64 = -1
	var waktuRek int64 = -1
	panjang := 0

	// Benchmark Iteratif
	if algoritma == "iteratif" || algoritma == "keduanya" {
		ulangan := 0
		mulai := time.Now()

		for {
			panjang, _ = LCSIterative(x, y)
			ulangan++

			if time.Since(mulai) >= 100*time.Millisecond {
				break
			}
		}

		waktuIter = time.Since(mulai).Nanoseconds() / int64(ulangan)
	}

	// Benchmark Rekursif dengan Memoization
	if algoritma == "rekursif" || algoritma == "keduanya" {
		ulangan := 0
		mulai := time.Now()

		for {
			panjang = LCSRecursive(x, y)
			ulangan++

			if time.Since(mulai) >= 100*time.Millisecond {
				break
			}
		}

		waktuRek = time.Since(mulai).Nanoseconds() / int64(ulangan)
	}

	// Menyimpan hasil pengujian
	hasil := Hasil{
		N:          n,
		Kasus:      kasus,
		IteratifNs: waktuIter,
		RekursifNs: waktuRek,
		PanjangLCS: panjang,
	}

	// Mengirim hasil ke frontend dalam bentuk JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(hasil)
}

func runServer() {
	// Membaca dataset manusia
	manusia, err := LoadDataset("dataset/human.txt")
	if err != nil {
		log.Fatal("Gagal membaca dataset human:", err)
	}

	// Membaca dataset simpanse
	simpanse, err := LoadDataset("dataset/chimpanzee.txt")
	if err != nil {
		log.Fatal("Gagal membaca dataset chimpanzee:", err)
	}

	// Mengambil sequence manusia terpanjang
	for _, d := range manusia {
		if len(d.Sequence) > len(genManusia) {
			genManusia = d.Sequence
		}
	}

	// Mengambil sequence simpanse terpanjang
	for _, d := range simpanse {
		if len(d.Sequence) > len(genSimpanse) {
			genSimpanse = d.Sequence
		}
	}

	fmt.Println("Panjang DNA manusia:", len(genManusia))
	fmt.Println("Panjang DNA simpanse:", len(genSimpanse))

	// Menghubungkan backend dengan frontend
	http.HandleFunc("/api/lcs", handler)
	http.Handle("/", http.FileServer(http.Dir("web")))

	fmt.Println("Server berjalan di http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}