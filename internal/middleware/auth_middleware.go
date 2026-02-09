package middleware

import (
	"context"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v4"
)

// biar gak bentrok sama library lain
type contextKey string

const (
	ContextUserID contextKey = "userID"
	ContextRole   contextKey = "role"
)

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Ambil Header Authorization
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Mana Token-nya? (Missing Authorization Header)", http.StatusUnauthorized)
			return
		}

		// 2. Format  Bearer <token>. butuh tokennya aja.
		tokenString := strings.Replace(authHeader, "Bearer ", "", 1)

		// 3. Parse & Validasi Token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Pastikan method signing-nya benar (HMAC)
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, http.ErrAbortHandler
			}
			return []byte(os.Getenv("JWT_SECRET")), nil
		})

		if err != nil || !token.Valid {
			http.Error(w, "Token Palsu atau Kadaluarsa!", http.StatusUnauthorized)
			return
		}

		// 4. Ambil data dari dalam Token
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "Token error", http.StatusUnauthorized)
			return
		}

		// 5. Simpan UserID dan Role ke dalam Context
		ctx := context.WithValue(r.Context(), ContextUserID, claims["user_id"])
		ctx = context.WithValue(ctx, ContextRole, claims["role"])

		// 6. Lanjut ke Handler berikutnya
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
