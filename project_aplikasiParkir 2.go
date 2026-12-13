package main

import "fmt"

const NMAX int = 1000

type petugas struct {
	id       string
	nama     string
	username string
	password string
}

type transaksi struct {
	noPol     string
	jenis     string
	jamMasuk  int
	jamKeluar int
	durasi    int
	biaya     int
	idPetugas string
}

type arrPetugas [NMAX]petugas
type arrTransaksi [NMAX]transaksi

var dataPetugas arrPetugas
var dataTransaksi arrTransaksi

func main() {
	var pilih int
	var dataPetugas arrPetugas
	var nPetugas int
	var nTransaksi int

	for pilih != 99 {

		fmt.Println()
		fmt.Println("=== APLIKASI PARKIR MALL ===")
		fmt.Println("1. Menu Admin")
		fmt.Println("2. Login Petugas")
		fmt.Println("99. Keluar")
		fmt.Print("Pilih Menu : ")
		fmt.Scan(&pilih)

		if pilih == 1 {
			menuAdmin(&dataPetugas, &nPetugas)
		} else if pilih == 2 {
			if loginPetugas(dataPetugas, nPetugas) {
				fmt.Println("Login berhasil")
				menuPetugas(&dataTransaksi, &nTransaksi)
			} else {
				fmt.Println("Username atau password salah")
			}
		} else {
			fmt.Print("Pilihan tidak valid")
		}
	}
}

func menuAdmin(P *arrPetugas, n *int) {
	var pilih int

	for pilih != 5 {

		fmt.Println()
		fmt.Println("===== MENU ADMIN =====")
		fmt.Println("1. Tambah Petugas")
		fmt.Println("2. Edit Petugas")
		fmt.Println("3. Hapus Petugas")
		fmt.Println("4. Tampilkan Petugas")
		fmt.Println("5. Kembali")
		fmt.Print("Pilih : ")
		fmt.Scan(&pilih)

		if pilih == 1 {
			tambahPetugas(P, n)
		} else if pilih == 2 {
			editPetugas(P, *n)
		} else if pilih == 3 {
			hapusPetugas(P, n)
		} else if pilih == 4 {
			tampilPetugas(*P, *n)
		} else {
			fmt.Print("Pilihan tidak valid")
		}
	}
}

func menuPetugas(T *arrTransaksi, nTransaksi *int) {
	var pilih int

	for pilih != 99 {

		fmt.Println()
		fmt.Println("=== MENU PETUGAS ===")
		fmt.Println("1. Tambah Transaksi")
		fmt.Println("2. Edit Transaksi")
		fmt.Println("3. Hapus Transaksi")
		fmt.Println("4. Cari Nopol sequential")
		fmt.Println("5. Cari Nopol binary")
		fmt.Println("6. Tampil Data")
		fmt.Println("7. Sort Biaya Asc")
		fmt.Println("8. Sort Biaya Desc")
		fmt.Println("9. Sort Nopol Asc")
		fmt.Println("10. Sort Nopol Desc")
		fmt.Println("11. Total Pendapatan")
		fmt.Println("99. Kembali")

		fmt.Print("Pilih : ")
		fmt.Scan(&pilih)

		if pilih == 1 {
			tambahTransaksi(T, nTransaksi)
		} else if pilih == 2 {
			editTransaksi(T, *nTransaksi)
		} else if pilih == 3 {
			hapusTransaksi(T, nTransaksi)
		} else if pilih == 4 {
			var noPol string
			var idx int

			fmt.Print("No Polisi : ")
			fmt.Scan(&noPol)

			idx = cariNopolSeq(*T, *nTransaksi, noPol)

			if idx != -1 {
				fmt.Println("Ditemukan")
				fmt.Println(T[idx].noPol)
			} else {
				fmt.Println("Tidak ditemukan")
			}
		} else if pilih == 5 {
			var noPol string
			var idx int

			fmt.Print("No Polisi : ")
			fmt.Scan(&noPol)

			idx = cariNopolBinary(*T, *nTransaksi, noPol)

			if idx != -1 {
				fmt.Println("Ditemukan")
				fmt.Println(T[idx].noPol)
			} else {
				fmt.Println("Tidak ditemukan")
			}
		} else if pilih == 6 {
			tampilTransaksi(*T, *nTransaksi)
		} else if pilih == 7 {
			selectionSortBiayaAsc(T, *nTransaksi)
			tampilTransaksi(*T, *nTransaksi)
		} else if pilih == 8 {
			selectionSortBiayaDesc(T, *nTransaksi)
			tampilTransaksi(*T, *nTransaksi)
		} else if pilih == 9 {
			insertionSortNopolAsc(T, *nTransaksi)
			tampilTransaksi(*T, *nTransaksi)
		} else if pilih == 10 {
			insertionSortNopolDesc(T, *nTransaksi)
			tampilTransaksi(*T, *nTransaksi)
		} else if pilih == 11 {
			fmt.Println("Total Pendapatan : ", totalPendapatan(*T, *nTransaksi))
		} else {
			fmt.Println("Pilihan tidak valid")
		}
	}
}

func hitungBiaya(jenis string, durasi int) int {
	var biaya int

	if jenis == "motor" {
		biaya = durasi * 2000
	} else {
		biaya = durasi * 5000
	}
	return biaya
}

func cariNopolSeq(T arrTransaksi, n int, x string) int {
	var i int

	i = 0
	for i < n {
		if T[i].noPol == x {
			return i
		}
		i++
	}
	return -1
}

func cariNopolBinary(T arrTransaksi, n int, x string) int {
	var left, right, mid int

	left = 0
	right = n - 1

	for left <= right {
		mid = (left + right) / 2
		if T[mid].noPol == x {
			return mid
		} else if T[mid].noPol < x {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return -1
}

func selectionSortBiayaAsc(T *arrTransaksi, n int) {
	var pass, i, idx int
	var temp transaksi

	for pass = 0; pass < n-1; pass++ {
		idx = pass
		for i = pass + 1; i < n; i++ {
			if T[i].biaya < T[idx].biaya {
				idx = i
			}
		}
		temp = T[pass]
		T[pass] = T[idx]
		T[idx] = temp
	}
}

func selectionSortBiayaDesc(T *arrTransaksi, n int) {
	var pass, i, idx int
	var temp transaksi

	for pass = 0; pass < n-1; pass++ {
		idx = pass
		for i = pass + 1; i < n; i++ {
			if T[i].biaya > T[idx].biaya {
				idx = i
			}
		}
		temp = T[pass]
		T[pass] = T[idx]
		T[idx] = temp
	}
}

func insertionSortNopolAsc(T *arrTransaksi, n int) {
	var pass, i int
	var temp transaksi

	for pass = 1; pass < n; pass++ {
		temp = T[pass]
		i = pass - 1
		for i >= 0 && T[i].noPol > temp.noPol {
			T[i+1] = T[i]
			i--
		}
		T[i+1] = temp
	}
}

func insertionSortNopolDesc(T *arrTransaksi, n int) {
	var pass, i int
	var temp transaksi

	for pass = 1; pass < n; pass++ {
		temp = T[pass]
		i = pass - 1
		for i >= 0 && T[i].noPol < temp.noPol {
			T[i+1] = T[i]
			i--
		}
		T[i+1] = temp
	}
}

func tambahPetugas(P *arrPetugas, n *int) {
	fmt.Println("Menu Tambah Petugas")
	fmt.Print("ID Petugas : ")
	fmt.Scan(&P[*n].id)
	fmt.Print("Nama Petugas : ")
	fmt.Scan(&P[*n].nama)
	fmt.Print("Username : ")
	fmt.Scan(&P[*n].username)
	fmt.Print("Password : ")
	fmt.Scan(&P[*n].password)
	*n++
}

func editPetugas(P *arrPetugas, n int) {
	var id string
	var idx int

	fmt.Println("=== Edit Petugas ===")
	fmt.Print("Masukkan ID Petugas : ")
	fmt.Scan(&id)
	idx = cariPetugas(*P, n, id)
	if idx != -1 {

		fmt.Print("Nama Baru     : ")
		fmt.Scan(&P[idx].nama)

		fmt.Print("Username Baru : ")
		fmt.Scan(&P[idx].username)

		fmt.Print("Password Baru : ")
		fmt.Scan(&P[idx].password)

		fmt.Println("Data berhasil diubah")

	} else {
		fmt.Println("Petugas tidak ditemukan")
	}
}

func hapusPetugas(P *arrPetugas, n *int) {
	var id string
	var idx, i int

	fmt.Println("=== Hapus Petugas ===")
	fmt.Print("Masukkan ID Petugas : ")
	fmt.Scan(&id)
	idx = cariPetugas(*P, *n, id)

	if idx != -1 {
		i = idx
		for i < *n-1 {
			P[i] = P[i+1]
			i++
		}
		*n = *n - 1
		fmt.Println("Data berhasil dihapus")
	} else {
		fmt.Println("Petugas tidak ditemukan")
	}
}

func cariPetugas(P arrPetugas, n int, id string) int {
	var i int

	i = 0
	for i < n {
		if P[i].id == id {
			return i
		}
		i++
	}
	return -1
}

func tampilPetugas(P arrPetugas, n int) {
	var i int

	fmt.Println()
	fmt.Println("=== DATA PETUGAS ===")
	if n == 0 {
		fmt.Println("Belum ada data")
	} else {
		for i = 0; i < n; i++ {
			fmt.Println("--------------------")
			fmt.Println("ID       :", P[i].id)
			fmt.Println("Nama     :", P[i].nama)
			fmt.Println("Username :", P[i].username)
		}
	}
}

func loginPetugas(P arrPetugas, n int) bool {
	var username, password string
	var i int
	var ketemu bool

	fmt.Print("Username : ")
	fmt.Scan(&username)

	fmt.Print("Password : ")
	fmt.Scan(&password)

	ketemu = false
	i = 0
	for i < n {
		if P[i].username == username &&
			P[i].password == password {

			ketemu = true
		}
		i++
	}
	return ketemu
}

func tambahTransaksi(T *arrTransaksi, n *int) {
	fmt.Println("=== Tambah Transaksi ===")

	fmt.Print("No Polisi : ")
	fmt.Scan(&T[*n].noPol)

	fmt.Print("Jenis (motor/mobil) : ")
	fmt.Scan(&T[*n].jenis)

	fmt.Print("Jam Masuk : ")
	fmt.Scan(&T[*n].jamMasuk)

	fmt.Print("Jam Keluar : ")
	fmt.Scan(&T[*n].jamKeluar)

	T[*n].durasi = T[*n].jamKeluar - T[*n].jamMasuk

	T[*n].biaya = hitungBiaya(
		T[*n].jenis,
		T[*n].durasi,
	)
	*n = *n + 1
	fmt.Println("Transaksi berhasil ditambah")
}

func editTransaksi(T *arrTransaksi, n int) {
	var noPol string
	var idx int

	fmt.Print("Nomor Polisi : ")
	fmt.Scan(&noPol)

	idx = cariNopolSeq(*T, n, noPol)
	if idx != -1 {

		fmt.Print("Jam Masuk Baru : ")
		fmt.Scan(&T[idx].jamMasuk)

		fmt.Print("Jam Keluar Baru : ")
		fmt.Scan(&T[idx].jamKeluar)

		T[idx].durasi = T[idx].jamKeluar - T[idx].jamMasuk

		T[idx].biaya = hitungBiaya(T[idx].jenis, T[idx].durasi)

		fmt.Println("Data berhasil diubah")
	} else {
		fmt.Println("Data tidak ditemukan")
	}
}

func hapusTransaksi(T *arrTransaksi, n *int) {
	var noPol string
	var idx, i int

	fmt.Print("Nomor Polisi : ")
	fmt.Scan(&noPol)

	idx = cariNopolSeq(*T, *n, noPol)

	if idx != -1 {
		i = idx
		for i < *n-1 {
			T[i] = T[i+1]
			i++
		}
		*n = *n - 1
		fmt.Println("Data berhasil dihapus")
	} else {
		fmt.Println("Data tidak ditemukan")
	}
}

func tampilTransaksi(T arrTransaksi, n int) {
	var i int

	fmt.Println("=== DATA TRANSAKSI ===")

	for i = 0; i < n; i++ {

		fmt.Println("----------------")

		fmt.Println("No Polisi :", T[i].noPol)
		fmt.Println("Jenis     :", T[i].jenis)
		fmt.Println("Durasi    :", T[i].durasi)
		fmt.Println("Biaya     :", T[i].biaya)
	}
}

func totalPendapatan(T arrTransaksi, n int) int {
	var i, total int

	total = 0
	for i = 0; i < n; i++ {
		total += T[i].biaya
	}
	return total
}
