package main

import "fmt"

func main() {
	// Data kamar
	var terisi1, terisi2, terisi3 bool
	var nama1, nama2, nama3 string
	var tunggak1, tunggak2, tunggak3 int

	const harga = 10000000 // harga sewa perbulan

	var pendapatan int
	var pilihan int

	pendapatan = 0
	pilihan = -1

	fmt.Println("==== KOS DIGITAL ====")
	for pilihan != 0 {
		fmt.Println("\n ===== KOS DIGITAL=====")
		fmt.Println("1. Lihat Data Kos")
		fmt.Println("2. Check In Kamar")
		fmt.Println("3. Check Out Kamar")
		fmt.Println("4. Bayar Sewa Kos")
		fmt.Println("5. Daftar Penunggak Sewa Kos")
		fmt.Println("6. Laporan Pendapatan")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih menu: ")
		pilihan = -1
		fmt.Scan(&pilihan)

		// menu 1 Lihat Data Kos
		if pilihan == 1 {
			fmt.Println("\n ===== DAFTAR KAMAR =====")
			if terisi1 {
				fmt.Println("Kamar 1: Terisi - Nama:", nama1, "- Tunggakan:", tunggak1)
			} else {
				fmt.Println("Kamar 1: Kosong")
			}
			if terisi2 {
				fmt.Println("Kamar 2: Terisi - Nama:", nama2, "- Tunggakan:", tunggak2)
			} else {
				fmt.Println("Kamar 2: Kosong")
			}
			if terisi3 {
				fmt.Println("Kamar 3: Terisi - Nama:", nama3, "- Tunggakan:", tunggak3)
			} else {
				fmt.Println("Kamar 3: Kosong")
			}
		}

		// menu 2 Check In Kamar
		if pilihan == 2 {
			var kamar int
			fmt.Println("//== CHECK IN KAMAR ==//")
			fmt.Print("Masukkan nomor kamar (1-3): ")
			fmt.Scan(&kamar)

			if kamar < 1 || kamar > 3 {
				fmt.Println("Error: kamar tidak ada")
			}

			if kamar == 1 {
				if terisi1 {
					fmt.Println("Kamar 1 sudah terisi")
				} else {
					fmt.Print("Masukkan nama penyewa: ")
					fmt.Scan(&nama1)
					terisi1 = true
					tunggak1 = harga
					fmt.Println("Check in kamar 1 berhasil")
					fmt.Println("Tunggakan sewa kamar 1: ", tunggak1)
				}
			}

			if kamar == 2 {
				if terisi2 {
					fmt.Println("Kamar 2 sudah terisi")
				} else {
					fmt.Print("Masukkan nama penyewa: ")
					fmt.Scan(&nama2)
					terisi2 = true
					tunggak2 = harga
					fmt.Println("Check in kamar 2 berhasil")
					fmt.Println("Tunggakan sewa kamar 2: ", tunggak2)
				}
			}

			if kamar == 3 {
				if terisi3 {
					fmt.Println("Kamar 3 sudah terisi")
				} else {
					fmt.Print("Masukkan nama penyewa: ")
					fmt.Scan(&nama3)
					terisi3 = true
					tunggak3 = harga
					fmt.Println("Check in kamar 3 berhasil")
					fmt.Println("Tunggakan sewa kamar 3: ", tunggak3)
				}
			}
		}

		// menu 3 Check Out Kamar
		if pilihan == 3 {
			var kamar int
			fmt.Println("//== CHECK OUT KAMAR ==//")
			fmt.Print("Masukkan nomor kamar (1-3): ")
			fmt.Scan(&kamar)

			if kamar < 1 || kamar > 3 {
				fmt.Println("Error: kamar tidak ada")
			}

			if kamar == 1 {
				if !terisi1 {
					fmt.Println("Error: kamar kosong")
				} else if tunggak1 > 0 {
					fmt.Println("Error: masih menunggak Rp", tunggak1)
				} else {
					terisi1 = false
					fmt.Println("Check out kamar 1 berhasil")
				}
			}

			if kamar == 2 {
				if !terisi2 {
					fmt.Println("Error: kamar kosong")
				} else if tunggak2 > 0 {
					fmt.Println("Error: masih menunggak Rp", tunggak2)
				} else {
					terisi2 = false
					fmt.Println("Check out kamar 2 berhasil")
				}
			}

			if kamar == 3 {
				if !terisi3 {
					fmt.Println("Error: kamar kosong")
				} else if tunggak3 > 0 {
					fmt.Println("Error: masih menunggak Rp", tunggak3)
				} else {
					terisi3 = false
					fmt.Println("Check out kamar 3 berhasil")
				}
			}
		}

		// menu 4 Bayar Sewa Kos
		if pilihan == 4 {
			var kamar int
			fmt.Println("//== BAYAR SEWA KOS ==//")
			fmt.Print("Masukkan nomor kamar (1-3): ")
			fmt.Scan(&kamar)

			if kamar < 1 || kamar > 3 {
				fmt.Println("Error: kamar tidak ada")
				continue
			}

			// Salin data kamar terpilih
			var terisi bool
			var tunggak int
			if kamar == 1 {
				terisi, tunggak = terisi1, tunggak1
			} else if kamar == 2 {
				terisi, tunggak = terisi2, tunggak2
			} else {
				terisi, tunggak = terisi3, tunggak3
			}

			if !terisi {
				fmt.Println("Error: kamar kosong")
			} else {
				var nominal int
				fmt.Print("Masukkan nominal pembayaran: ")
				fmt.Scan(&nominal)

				if nominal <= 0 {
					fmt.Println("Error: nominal harus lebih dari 0")
				} else if nominal > tunggak {
					fmt.Println("Error: melebihi tunggakan, sisa tunggakan: Rp", tunggak)
				} else {
					tunggak -= nominal
					pendapatan += nominal
					fmt.Println("Pembayaran berhasil, sisa tunggakan: Rp", tunggak)
				}
			}

			// Tulis perubahan ke variabel kamar
			if kamar == 1 {
				tunggak1 = tunggak
			} else if kamar == 2 {
				tunggak2 = tunggak
			} else {
				tunggak3 = tunggak
			}
		}

		// menu 5 Daftar Penunggak Sewa Kos
		if pilihan == 5 {
			fmt.Println("//== PENUNGGAK SEWA ==//")

			if tunggak1 > 0 {
				fmt.Println("Kamar 1 -", nama1, "- Rp", tunggak1)
			}
			if tunggak2 > 0 {
				fmt.Println("Kamar 2 -", nama2, "- Rp", tunggak2)
			}
			if tunggak3 > 0 {
				fmt.Println("Kamar 3 -", nama3, "- Rp", tunggak3)
			}

			if tunggak1 == 0 && tunggak2 == 0 && tunggak3 == 0 {
				fmt.Println("Tidak ada penunggak")
			}
		}

		// menu 6 Laporan Pendapatan
		if pilihan == 6 {
			jumlah := 0
			if terisi1 {
				jumlah++
			}
			if terisi2 {
				jumlah++
			}
			if terisi3 {
				jumlah++
			}
			hunian := jumlah * 100 / 3

			fmt.Println("//== LAPORAN PENDAPATAN ==//")
			fmt.Println("Pendapatan total: Rp", pendapatan)
			fmt.Printf("Tingkat hunian: %d%%\n", hunian)
		}

		// menu 0 Keluar
		if pilihan == 0 {
			fmt.Println("Terima kasih!")
		}

		// pilihan selain 0-6
		if pilihan < 0 || pilihan > 6 {
			fmt.Println("Error: menu tidak valid")
		}
	} // tutup for
} // tutup func main
