package entity

import "time"

// Header Transaksi (Nota)
type Transaction struct {
	ID         uint                `gorm:"primaryKey" json:"id"`
	UserID     uint                `json:"user_id"`
	AddressID  uint                `json:"address_id"`
	TotalPrice int                 `json:"total_price"`
	Invoice    string              `json:"invoice"` // INV-TIMESTAMP
	Details    []TransactionDetail `json:"details"` // Barang apa aja yg dibeli
	CreatedAt  time.Time           `json:"created_at"`
}

// Detail Barang yang dibeli
type TransactionDetail struct {
	ID            uint `gorm:"primaryKey" json:"id"`
	TransactionID uint `json:"transaction_id"`
	ProductID     uint `json:"product_id"`
	Quantity      int  `json:"quantity"`
	Price         int  `json:"price"`
}

// Log Perubahan Produk (Audit Trail)
type ProductLog struct {
	ID            uint      `gorm:"primaryKey"`
	ProductID     uint      `json:"product_id"`
	PreviousStock int       `json:"previous_stock"`
	NewStock      int       `json:"new_stock"`
	Action        string    `json:"action"`
	CreatedAt     time.Time `json:"created_at"`
}
