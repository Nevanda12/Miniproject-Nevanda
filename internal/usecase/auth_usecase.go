package usecase

import (
	"errors"
	"go-ecommerce/internal/entity"
	"go-ecommerce/internal/repository"
	"go-ecommerce/pkg/token"

	"golang.org/x/crypto/bcrypt"
)

type AuthUsecase struct {
	userRepo *repository.UserRepository
}

func NewAuthUsecase(userRepo *repository.UserRepository) *AuthUsecase {
	return &AuthUsecase{userRepo}
}

// Register
func (u *AuthUsecase) Register(req entity.User) error {
	// 1. Cek No HP Unik (Email sudah dicek otomatis oleh GORM via struct tag `unique`)
	if u.userRepo.IsNoHPExist(req.NoHP) {
		return errors.New("nomor HP sudah terdaftar")
	}

	// 2. Hash Password pokoknya jangan simpan password polos pak
	hashedPwd, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	req.Password = string(hashedPwd)

	// 3. Set Role default
	req.Role = "user"

	// 4. Panggil Repo
	return u.userRepo.CreateUser(&req)
}

// Login
func (u *AuthUsecase) Login(email, password string) (string, error) {
	// 1. Cari user by email
	user, err := u.userRepo.FindByEmail(email)
	if err != nil {
		return "", errors.New("email atau password salah")
	}

	// 2. Cek password cocok gak sama hash
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errors.New("email atau password salah")
	}

	// 3. Generate JWT Token
	tokenString, err := token.GenerateToken(user.ID, user.Role)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// ... fungsi Register & Login yang lama ...

func (u *AuthUsecase) UpdateProfile(userID uint, name, noHP string) error {
	// Kita bikin objek user baru dgn ID yg sesuai login
	user := entity.User{
		ID:   userID,
		Name: name,
		NoHP: noHP,
	}

	return u.userRepo.UpdateUser(&user)
}
