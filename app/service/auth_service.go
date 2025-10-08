// File: app/service/auth_service.go
package service

import (
	"database/sql"
	"praktikum5/app/model"
	"praktikum5/app/repository"
	"praktikum5/utils"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type AuthService struct {
	Repo *repository.AuthRepository
}

// Ini adalah fungsi Login yang akan dipanggil oleh router.
// Isinya adalah kode dari auth_handler.go Anda yang sudah dimodifikasi.
func (s *AuthService) Login(c *fiber.Ctx) error {
	// 1. Parsing request body (Tugas terkait HTTP)
	var req model.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Request body tidak valid"})
	}

	if req.Username == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Username dan password harus diisi"})
	}

	// 2. Panggil Repository untuk mengambil data user
	user, passwordHash, err := s.Repo.FindUserByUsername(req.Username)
	if err != nil {
		if err == sql.ErrNoRows {
			// Jika user tidak ditemukan, kembalikan error Unauthorized
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Username atau password salah"})
		}
		// Jika ada error lain dari database
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Error database: " + err.Error()})
	}

	// 3. Cek password (Logika Bisnis)
	if !utils.CheckPassword(req.Password, strings.TrimSpace(passwordHash)) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Username atau password salah"})
	}

	// 4. Generate Token (Logika Bisnis)
	token, err := utils.GenerateToken(user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal membuat token"})
	}

	// 5. Siapkan dan kirim response sukses (Tugas terkait HTTP)
	response := model.LoginResponse{
		User:  user,
		Token: token,
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Login berhasil",
		"data":    response,
	})
}