package main

import "fmt"

const NMAX int = 100

type petugas struct {
	id       string
	nama     string
	username string
	password string
}

type transaksi struct {
	noPol       string
	jenis       string
	jamMasuk    int
	jamKeluar   int
	durasi      int
	biaya       int
	namaPetugas string
}

var dataPetugas [NMAX]petugas
var dataTransaksi [NMAX]transaksi

var nPetugas int
var nTransaksi int

func tambahPetugas() {
	fmt.Print("ID: ")
	fmt.Scan(&dataPetugas[nPetugas].id)

	fmt.Print("Nama: ")
	fmt.Scan(&dataPetugas[nPetugas].nama)

	fmt.Print("Username: ")
	fmt.Scan(&dataPetugas[nPetugas].username)

	fmt.Print("Password: ")
	fmt.Scan(&dataPetugas[nPetugas].password)

	nPetugas++
}

func tampilPetugas() {
	var i int

	fmt.Println("=== DATA PETUGAS ===")

	for i = 0; i < nPetugas; i++ {
		fmt.Println(dataPetugas[i].id,
			dataPetugas[i].nama,
			dataPetugas[i].username)
	}
}

func cariPetugas(id string) int {
	var i int

	i = 0

	for i < nPetugas {
		if dataPetugas[i].id == id {
			return i
		}
		i++
	}

	return -1
}

func editPetugas() {
	var id string
	var idx int

	fmt.Print("ID yang dicari: ")
	fmt.Scan(&id)

	idx = cariPetugas(id)

	if idx == -1 {
		fmt.Println("Petugas tidak ditemukan")
	} else {
		fmt.Print("Nama baru: ")
		fmt.Scan(&dataPetugas[idx].nama)

		fmt.Print("Username baru: ")
		fmt.Scan(&dataPetugas[idx].username)

		fmt.Print("Password baru: ")
		fmt.Scan(&dataPetugas[idx].password)
	}
}

func hapusPetugas() {
	var id string
	var idx, i int

	fmt.Print("ID yang dihapus: ")
	fmt.Scan(&id)

	idx = cariPetugas(id)

	if idx == -1 {
		fmt.Println("Petugas tidak ditemukan")
	} else {
		i = idx

		for i < nPetugas-1 {
			dataPetugas[i] = dataPetugas[i+1]
			i++
		}

		nPetugas--

		fmt.Println("Data berhasil dihapus")
	}
}

func loginPetugas() bool {
	var user, pass string
	var i int

	fmt.Print("Username: ")
	fmt.Scan(&user)

	fmt.Print("Password: ")
	fmt.Scan(&pass)

	i = 0

	for i < nPetugas {
		if dataPetugas[i].username == user &&
			dataPetugas[i].password == pass {

			fmt.Println("Login berhasil")
			return true
		}
		i++
	}

	fmt.Println("Login gagal")
	return false
}

func hitungBiaya(jenis string, durasi int) int {
	if jenis == "motor" {
		return durasi * 2000
	} else {
		return durasi * 5000
	}
}

func tambahTransaksi() {
	fmt.Print("Nomor Polisi: ")
	fmt.Scan(&dataTransaksi[nTransaksi].noPol)

	fmt.Print("Jenis kendaraan (motor/mobil): ")
	fmt.Scan(&dataTransaksi[nTransaksi].jenis)

	fmt.Print("Jam masuk: ")
	fmt.Scan(&dataTransaksi[nTransaksi].jamMasuk)

	fmt.Print("Jam keluar: ")
	fmt.Scan(&dataTransaksi[nTransaksi].jamKeluar)

	fmt.Print("Nama petugas: ")
	fmt.Scan(&dataTransaksi[nTransaksi].namaPetugas)

	dataTransaksi[nTransaksi].durasi =
		dataTransaksi[nTransaksi].jamKeluar -
			dataTransaksi[nTransaksi].jamMasuk

	dataTransaksi[nTransaksi].biaya =
		hitungBiaya(
			dataTransaksi[nTransaksi].jenis,
			dataTransaksi[nTransaksi].durasi,
		)

	nTransaksi++

	fmt.Println("Transaksi berhasil ditambah")
}

func tampilTransaksi() {
	var i int

	fmt.Println("=== DATA PARKIR ===")

	for i = 0; i < nTransaksi; i++ {
		fmt.Println(
			dataTransaksi[i].noPol,
			dataTransaksi[i].jenis,
			dataTransaksi[i].durasi,
			dataTransaksi[i].biaya,
		)
	}
}

func cariKendaraan(noPol string) int {
	var i int

	i = 0

	for i < nTransaksi {
		if dataTransaksi[i].noPol == noPol {
			return i
		}
		i++
	}

	return -1
}

func editTransaksi() {
	var noPol string
	var idx int

	fmt.Print("Nomor polisi yang dicari: ")
	fmt.Scan(&noPol)

	idx = cariKendaraan(noPol)

	if idx == -1 {
		fmt.Println("Data tidak ditemukan")
	} else {

		fmt.Print("Jam keluar baru: ")
		fmt.Scan(&dataTransaksi[idx].jamKeluar)

		dataTransaksi[idx].durasi =
			dataTransaksi[idx].jamKeluar -
				dataTransaksi[idx].jamMasuk

		dataTransaksi[idx].biaya =
			hitungBiaya(
				dataTransaksi[idx].jenis,
				dataTransaksi[idx].durasi,
			)

		fmt.Println("Data berhasil diedit")
	}
}

func hapusTransaksi() {
	var noPol string
	var idx, i int

	fmt.Print("Nomor polisi yang dihapus: ")
	fmt.Scan(&noPol)

	idx = cariKendaraan(noPol)

	if idx == -1 {
		fmt.Println("Data tidak ditemukan")
	} else {

		i = idx

		for i < nTransaksi-1 {
			dataTransaksi[i] = dataTransaksi[i+1]
			i++
		}

		nTransaksi--

		fmt.Println("Data berhasil dihapus")
	}
}

func selectionSortBiayaAsc() {
	var i, j, idx int
	var temp transaksi

	for i = 0; i < nTransaksi-1; i++ {

		idx = i

		for j = i + 1; j < nTransaksi; j++ {

			if dataTransaksi[j].biaya <
				dataTransaksi[idx].biaya {

				idx = j
			}
		}

		temp = dataTransaksi[i]
		dataTransaksi[i] = dataTransaksi[idx]
		dataTransaksi[idx] = temp
	}
}

func selectionSortBiayaDesc() {
	var i, j, idx int
	var temp transaksi

	for i = 0; i < nTransaksi-1; i++ {

		idx = i

		for j = i + 1; j < nTransaksi; j++ {

			if dataTransaksi[j].biaya >
				dataTransaksi[idx].biaya {

				idx = j
			}
		}

		temp = dataTransaksi[i]
		dataTransaksi[i] = dataTransaksi[idx]
		dataTransaksi[idx] = temp
	}
}

func insertionSortNopolAsc() {
	var i, j int
	var temp transaksi

	for i = 1; i < nTransaksi; i++ {

		temp = dataTransaksi[i]
		j = i - 1

		for j >= 0 &&
			dataTransaksi[j].noPol > temp.noPol {

			dataTransaksi[j+1] = dataTransaksi[j]
			j--
		}

		dataTransaksi[j+1] = temp
	}
}

func insertionSortNopolDesc() {
	var i, j int
	var temp transaksi

	for i = 1; i < nTransaksi; i++ {

		temp = dataTransaksi[i]
		j = i - 1

		for j >= 0 &&
			dataTransaksi[j].noPol < temp.noPol {

			dataTransaksi[j+1] = dataTransaksi[j]
			j--
		}

		dataTransaksi[j+1] = temp
	}
}

func binarySearch(noPol string) int {
	var left, right, mid int

	left = 0
	right = nTransaksi - 1

	for left <= right {

		mid = (left + right) / 2

		if dataTransaksi[mid].noPol == noPol {
			return mid
		}

		if dataTransaksi[mid].noPol < noPol {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return -1
}

func totalPendapatan() {
	var i, total int

	total = 0

	for i = 0; i < nTransaksi; i++ {
		total = total + dataTransaksi[i].biaya
	}

	fmt.Println("Total pendapatan:", total)
}

func main() {
	var menu int
	var login bool
	var noPol string
	var idx int

	login = false

	for menu != 99 {

		fmt.Println()
		fmt.Println("=== APLIKASI PARKIR ===")
		fmt.Println("1. Tambah Petugas")
		fmt.Println("2. Tampil Petugas")
		fmt.Println("3. Edit Petugas")
		fmt.Println("4. Hapus Petugas")
		fmt.Println("5. Login Petugas")
		fmt.Println("6. Tambah Transaksi")
		fmt.Println("7. Tampil Transaksi")
		fmt.Println("8. Edit Transaksi")
		fmt.Println("9. Hapus Transaksi")
		fmt.Println("10. Cari Kendaraan")
		fmt.Println("11. Sort Biaya Asc")
		fmt.Println("12. Sort Biaya Desc")
		fmt.Println("13. Sort Nopol Asc")
		fmt.Println("14. Sort Nopol Desc")
		fmt.Println("15. Binary Search Nopol")
		fmt.Println("16. Total Pendapatan")
		fmt.Println("99. Keluar")

		fmt.Print("Pilih menu: ")
		fmt.Scan(&menu)

		if menu == 1 {
			tambahPetugas()
		} else if menu == 2 {
			tampilPetugas()
		} else if menu == 3 {
			editPetugas()
		} else if menu == 4 {
			hapusPetugas()
		} else if menu == 5 {
			login = loginPetugas()
		} else if menu == 6 {
			if login {
				tambahTransaksi()
			}
		} else if menu == 7 {
			tampilTransaksi()
		} else if menu == 8 {
			editTransaksi()
		} else if menu == 9 {
			hapusTransaksi()
		} else if menu == 10 {

			fmt.Print("Masukkan nopol: ")
			fmt.Scan(&noPol)

			idx = cariKendaraan(noPol)

			if idx == -1 {
				fmt.Println("Kendaraan tidak ditemukan")
			} else {
				fmt.Println(
					dataTransaksi[idx].noPol,
					dataTransaksi[idx].jenis,
					dataTransaksi[idx].biaya,
				)
			}

		} else if menu == 11 {
			selectionSortBiayaAsc()
			fmt.Println("Berhasil sort ascending")
		} else if menu == 12 {
			selectionSortBiayaDesc()
			fmt.Println("Berhasil sort descending")
		} else if menu == 13 {
			insertionSortNopolAsc()
			fmt.Println("Berhasil sort ascending")
		} else if menu == 14 {
			insertionSortNopolDesc()
			fmt.Println("Berhasil sort descending")
		} else if menu == 15 {

			insertionSortNopolAsc()

			fmt.Print("Masukkan nopol: ")
			fmt.Scan(&noPol)

			idx = binarySearch(noPol)

			if idx == -1 {
				fmt.Println("Data tidak ditemukan")
			} else {
				fmt.Println(
					dataTransaksi[idx].noPol,
					dataTransaksi[idx].jenis,
					dataTransaksi[idx].biaya,
				)
			}

		} else if menu == 16 {
			totalPendapatan()
		}
	}
}
