package models

type CreateProduk struct {
	NamaProduk string `json:"nama_produk" binding:"required"`
	Kategori   string `json:"kategori" binding:"required"`
	Harga      int    `json:"harga" binding:"required"`
	Stok       int    `json:"stok" binding:"required"`
	Gambar     string `json:"gambar"` // boleh kosong
}

type Laporan struct {
	Username    string `json:"username"`
	Produk      string `json:"produk"`
	TotalBarang int64  `json:"total_barang"`
	TotalHarga  int64  `json:"total_harga"`
	Kategori    string `json:"kategori"`
}

type Produk struct {
	IDProduk   int    `json:"id_produk"`
	NamaProduk string `json:"nama_produk"`
	Kategori   string `json:"kategori"`
	Harga      int64  `json:"harga"`
	Stok       int    `json:"stok"`
	Gambar     string `json:"gambar"`
}
