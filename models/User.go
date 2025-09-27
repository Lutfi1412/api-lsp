package models

type CreateUser struct {
	FullName string `json:"nama"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type CreateTransaksi struct {
	IDUser           int    `json:"id_user"`
	IDProduk         int    `json:"id_produk" binding:"required"`
	MetodePembayaran string `json:"metode_pembayaran" binding:"required"`
	TotalBarang      int    `json:"total_barang" binding:"required"`
}

type GetSnap struct {
	IDProduk    int `json:"id_produk" binding:"required"`
	TotalBarang int `json:"total_barang" binding:"required"`
}

type Login struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
