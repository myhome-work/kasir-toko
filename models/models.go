package models

type Barang struct {
	ID    int    `json:"id"`
	Nama  string `json:"nama"`
	Harga int    `json:"harga"`
	Stok  int    `json:"stok"`
}

type TransaksiRequest struct {
	BarangID int `json:"barang_id"`
	Jumlah   int `json:"jumlah"`
}

type Transaksi struct {
	ID         int    `json:"id"`
	BarangID   int    `json:"barang_id"`
	NamaBarang string `json:"nama_barang,omitempty"`
	Jumlah     int    `json:"jumlah"`
	TotalHarga int    `json:"total_harga"`
}
