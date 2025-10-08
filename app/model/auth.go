package model

import (
	"github.com/golang-jwt/jwt/v5"
	"time"
)

// User struct untuk data dari tabel users
type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

// Request body untuk login
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Response setelah login berhasil
type LoginResponse struct {
	User  User   `json:"user"`
	Token string `json:"token"`
}

// Custom claims untuk JWT
type JWTClaims struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}