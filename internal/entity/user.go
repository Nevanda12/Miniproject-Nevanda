package entity

import (
	"time"

	"gorm.io/gorm"
)

// User merepresentasikan tabel 'users'
type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `json:"name"`
	Email     string         `gorm:"unique" json:"email"`
	NoHP      string         `gorm:"unique" json:"no_hp"`
	Password  string         `json:"password,omitempty"`
	Role      string         `json:"role"`
	Toko      Toko           `json:"toko,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Toko merepresentasikan tabel tokos
type Toko struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `json:"user_id"`
	Name      string    `json:"name"`
	Url       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
