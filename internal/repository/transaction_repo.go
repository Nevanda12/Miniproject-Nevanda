package repository

import (
	"errors"
	"fmt"
	"time"

	"go-ecommerce/internal/entity"

	"gorm.io/gorm"
)

type TransactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{db}
}

// Request beli barang (Struct Input)
// PERHATIKAN: Tidak ada koma (,) di akhir baris field struct!
type CheckoutItem struct {
	ProductID uint `json:"product_id"`
	Quantity  int  `json:"quantity"`
}

func (r *TransactionRepository) CreateTransaction(userID, addressID uint, items []CheckoutItem) error {
	// KITA MULAI DB TRANSACTION
	return r.db.Transaction(func(tx *gorm.DB) error {

		totalPrice := 0
		var details []entity.TransactionDetail

		// 1. Loop setiap barang yang mau dibeli
		for _, item := range items {
			var product entity.Product

			// Cek apakah produk ada di database
			if err := tx.Where("id = ?", item.ProductID).First(&product).Error; err != nil {
				return errors.New("produk tidak ditemukan (pastikan ID benar)")
			}

			// 2. Cek Stok Cukup Gak
			if product.Stock < item.Quantity {
				return fmt.Errorf("stok %s kurang (sisa: %d)", product.Name, product.Stock)
			}

			// 3. Catat data stok lama buat Log
			oldStock := product.Stock
			newStock := product.Stock - item.Quantity

			// 4. Update Stok Produk
			if err := tx.Model(&product).Update("stock", newStock).Error; err != nil {
				return err
			}

			// 5. BUAT LOG PRODUK
			log := entity.ProductLog{
				ProductID:     product.ID,
				PreviousStock: oldStock,
				NewStock:      newStock,
				Action:        "purchase",
				CreatedAt:     time.Now(),
			}
			if err := tx.Create(&log).Error; err != nil {
				return err
			}

			// 6. Hitung Harga & Siapkan Detail
			subTotal := product.Price * item.Quantity
			totalPrice += subTotal

			details = append(details, entity.TransactionDetail{
				ProductID: product.ID,
				Quantity:  item.Quantity,
				Price:     product.Price,
			})
		}

		// 7. Simpan Header Transaksi (Nota)
		trx := entity.Transaction{
			UserID:     userID,
			AddressID:  addressID,
			TotalPrice: totalPrice,
			Invoice:    fmt.Sprintf("INV-%d", time.Now().Unix()),
			Details:    details,
		}

		if err := tx.Create(&trx).Error; err != nil {
			return err
		}

		return nil // Commit Transaction
	})
}
