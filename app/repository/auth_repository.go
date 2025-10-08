// File: app/repository/auth_repository.go
package repository

import (
	"database/sql"
	"praktikum5/app/model" // Sesuaikan nama modul
)

type AuthRepository struct {
	DB *sql.DB
}

// Fungsi ini hanya mencari user berdasarkan username dan mengembalikan data mentahnya dari DB
func (r *AuthRepository) FindUserByUsername(username string) (model.User, string, error) {
	var user model.User
	var passwordHash string // Kita pisahkan hash password untuk diperiksa di service

	query := "SELECT id, username, email, password_hash, role, created_at FROM users WHERE username = $1"
	
	err := r.DB.QueryRow(query, username).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&passwordHash, // Disimpan ke variabel terpisah
		&user.Role,
		&user.CreatedAt,
	)

	// Mengembalikan user, hash password, dan error (jika ada)
	return user, passwordHash, err
}