package repository

import (
	"go-ecommerce/internal/entity"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db}
}

// CreateUser menyimpan user baru dan membuat Toko otomatis (Transaction DB)
func (r *UserRepository) CreateUser(user *entity.User) error {

	return r.db.Transaction(func(tx *gorm.DB) error {
		// 1. Simpan User
		if err := tx.Create(user).Error; err != nil {
			return err
		}

		// 2. Buat Toko Otomatis
		toko := entity.Toko{
			UserID: user.ID,
			Name:   "Toko " + user.Name, // Default nama toko
			Url:    "toko-" + user.NoHP, // Default URL unik
		}

		if err := tx.Create(&toko).Error; err != nil {
			return err
		}

		return nil
	})
}

// FindByEmail cari user buat login
func (r *UserRepository) FindByEmail(email string) (*entity.User, error) {
	var user entity.User
	err := r.db.Where("email = ?", email).First(&user).Error
	return &user, err
}

// Cek apakah No HP sudah ada
func (r *UserRepository) IsNoHPExist(noHP string) bool {
	var count int64
	r.db.Model(&entity.User{}).Where("no_hp = ?", noHP).Count(&count)
	return count > 0
}

// Tambahan di internal/repository/user_repo.go
func (r *UserRepository) FindTokoByUserID(userID uint) (*entity.Toko, error) {
	var toko entity.Toko
	err := r.db.Where("user_id = ?", userID).First(&toko).Error
	return &toko, err
}

func (r *UserRepository) UpdateUser(user *entity.User) error {
	// Hanya update kolom tertentu kek Name, Email biar password gak kereset kalau kosong
	return r.db.Model(user).Updates(user).Error
}

// Update data Toko
func (r *UserRepository) UpdateToko(toko *entity.Toko) error {
	return r.db.Model(toko).Updates(toko).Error
}

// Cek apakah Nama Toko sudah ada
func (r *UserRepository) IsTokoNameExist(name string) bool {
	var count int64
	r.db.Model(&entity.Toko{}).Where("name = ?", name).Count(&count)
	return count > 0
}
