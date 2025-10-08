package service

import (
	"database/sql"
	"praktikum5/app/model"
	"praktikum5/app/repository"
	"strconv"
	"strings" // <-- Tambahkan import ini
	// "github.com/golang-jwt/jwt/v5"
	// "fmt"      

	"github.com/gofiber/fiber/v2"
)

type PekerjaanService struct {
	Repo *repository.PekerjaanRepository
}

func (s *PekerjaanService) GetAllPekerjaanWithParams(c *fiber.Ctx) error {
	// 1. Mengambil Parameter Kueri dari URL
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	sortBy := c.Query("sortBy", "id")
	order := c.Query("order", "asc")
	search := c.Query("search", "")

	// 2. Menghitung Offset
	offset := (page - 1) * limit

	// 3. Validasi Input untuk keamanan
	sortByWhitelist := map[string]bool{
		"id":                  true,
		"nama_perusahaan":     true,
		"posisi_jabatan":      true,
		"bidang_industri":     true,
		"tanggal_mulai_kerja": true,
	}
	if !sortByWhitelist[sortBy] {
		sortBy = "id" // Kembali ke default jika input tidak valid
	}
	if strings.ToLower(order) != "desc" {
		order = "asc"
	}

	// 4. Memanggil Repository dengan parameter
	pekerjaan, err := s.Repo.GetAllPekerjaanWithParams(search, sortBy, order, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Gagal mengambil data pekerjaan",
		})
	}

	total, err := s.Repo.CountPekerjaan(search)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Gagal menghitung total data pekerjaan",
		})
	}

	// 5. Menyusun Response JSON yang terstruktur
	return c.JSON(model.PekerjaanResponse{
		Data: pekerjaan,
		Meta: model.MetaInfo{
			Page:   page,
			Limit:  limit,
			Total:  total,
			Pages:  (total + limit - 1) / limit,
			SortBy: sortBy,
			Order:  order,
			Search: search,
		},
	})
}

func (s *PekerjaanService) GetPekerjaanByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "ID pekerjaan tidak valid",
		})
	}

	pekerjaan, err := s.Repo.GetPekerjaanByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"success": false,
				"message": "Pekerjaan tidak ditemukan",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Gagal mengambil data pekerjaan: " + err.Error(),
		})
	}
	return c.JSON(fiber.Map{
		"success": true,
		"message": "Data pekerjaan berhasil diambil",
		"data":    pekerjaan,
	})
}

func (s *PekerjaanService) GetPekerjaanByAlumniID(c *fiber.Ctx) error {
	alumniID, err := strconv.Atoi(c.Params("alumni_id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "ID alumni tidak valid",
		})
	}

	pekerjaan, err := s.Repo.GetPekerjaanByAlumniID(alumniID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Gagal mengambil data pekerjaan: " + err.Error(),
		})
	}
	return c.JSON(fiber.Map{
		"success": true,
		"message": "Data pekerjaan untuk alumni berhasil diambil",
		"data":    pekerjaan,
	})
}

func (s *PekerjaanService) CreatePekerjaan(c *fiber.Ctx) error {
	var p model.PekerjaanAlumni
	if err := c.BodyParser(&p); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Request body tidak valid",
		})
	}

	if p.AlumniID == 0 || p.NamaPerusahaan == "" || p.PosisiJabatan == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Field alumni_id, nama_perusahaan, dan posisi_jabatan wajib diisi",
		})
	}

	newID, err := s.Repo.CreatePekerjaan(&p)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Gagal menambah pekerjaan: " + err.Error(),
		})
	}

	newPekerjaan, _ := s.Repo.GetPekerjaanByID(newID)
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "Pekerjaan berhasil ditambahkan",
		"data":    newPekerjaan,
	})
}

func (s *PekerjaanService) UpdatePekerjaan(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "ID tidak valid",
		})
	}

	var p model.PekerjaanAlumni
	if err := c.BodyParser(&p); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Request body tidak valid",
		})
	}

	rowsAffected, err := s.Repo.UpdatePekerjaan(id, &p)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Gagal mengupdate pekerjaan: " + err.Error(),
		})
	}
	if rowsAffected == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Pekerjaan tidak ditemukan",
		})
	}

	updatedPekerjaan, _ := s.Repo.GetPekerjaanByID(id)
	return c.JSON(fiber.Map{
		"success": true,
		"message": "Pekerjaan berhasil diupdate",
		"data":    updatedPekerjaan,
	})
}

func (s *PekerjaanService) DeletePekerjaan(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "ID tidak valid",
		})
	}

	rowsAffected, err := s.Repo.DeletePekerjaan(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Gagal menghapus pekerjaan: " + err.Error(),
		})
	}
	if rowsAffected == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Pekerjaan tidak ditemukan",
		})
	}
	return c.JSON(fiber.Map{"success": true, "message": "Pekerjaan berhasil dihapus"})
}

// func (s *PekerjaanService) SoftDeletePekerjaanByID(c *fiber.Ctx) error {
// 	id, err := strconv.Atoi(c.Params("id"))
// 	if err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
// 			"success": false, "message": "ID pekerjaan tidak valid",
// 		})
// 	}

// 	err = s.Repo.SoftDeletePekerjaanByID(id)
// 	if err != nil {
// 		if err == sql.ErrNoRows {
// 			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
// 				"success": false, "message": "Data pekerjaan alumni tidak ditemukan",
// 			})
// 		}
// 		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"success": false, "message": "Gagal menghapus data pekerjaan alumni: " + err.Error(),
// 		})
// 	}

// 	return c.JSON(fiber.Map{
// 		"success": true, "message": "Data pekerjaan alumni berhasil dihapus",
// 	})
// }


func (s *PekerjaanService) SoftDeletePekerjaanByID(c *fiber.Ctx) error {
	pekerjaanID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "ID pekerjaan tidak valid"})
	}

	loggedInUserID := c.Locals("user_id").(int)
	loggedInUserRole := c.Locals("role").(string)

	if loggedInUserRole != "admin" {
		ownerUserID, err := s.Repo.GetOwnerIDByPekerjaanID(pekerjaanID)
		if err != nil {
			if err == sql.ErrNoRows {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"success": false, "message": "Data pekerjaan tidak ditemukan"})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": "Gagal verifikasi data"})
		}
		if ownerUserID != loggedInUserID {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"success": false, "message": "Akses ditolak. Anda bukan pemilik data ini."})
		}
	}

	err = s.Repo.SoftDeletePekerjaanByID(pekerjaanID)
	if err != nil {
		if err == sql.ErrNoRows {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"success": false, "message": "Data pekerjaan tidak ditemukan saat akan dihapus"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": "Gagal menghapus data: " + err.Error()})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Riwayat pekerjaan berhasil dihapus",
	})
}

// func (s *PekerjaanService) RestorePekerjaanByID(c *fiber.Ctx) error {
// 	id, err := strconv.Atoi(c.Params("id"))
// 	if err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
// 			"success": false, "message": "ID pekerjaan tidak valid",
// 		})
// 	}

// 	err = s.Repo.RestorePekerjaanByID(id)
// 	if err != nil {
// 		if err == sql.ErrNoRows {
// 			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
// 				"success": false, "message": "Data pekerjaan alumni tidak ditemukan",
// 			})
// 		}
// 		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"success": false, "message": "Gagal mengembalikan data pekerjaan alumni: " + err.Error(),
// 		})
// 	}

// 	return c.JSON(fiber.Map{
// 		"success": true, "message": "Data pekerjaan alumni berhasil dikembalikan",
// 	})
// }

func (s *PekerjaanService) GetAllSoftDeletedPekerjaan(c *fiber.Ctx) error {
	pekerjaan_alumni, err := s.Repo.GetAllSoftDeletedPekerjaan()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Gagal mengambil data soft deleted pekerjaan alumni: " + err.Error(),
		})
	}
	return c.JSON(fiber.Map{
		"success": true,
		"message": "Data soft deleted pekerjaan alumni berhasil diambil",
		"data":    pekerjaan_alumni,
	})
}


func (s *PekerjaanService) RestorePekerjaanByID(c *fiber.Ctx) error {
	pekerjaanID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "ID pekerjaan tidak valid"})
	}

	loggedInUserID := c.Locals("user_id").(int)
	loggedInUserRole := c.Locals("role").(string)

	if loggedInUserRole != "admin" {
		ownerUserID, err := s.Repo.GetOwnerIDByPekerjaanID(pekerjaanID)
		if err != nil {
			if err == sql.ErrNoRows {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"success": false, "message": "Data pekerjaan tidak ditemukan"})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": "Gagal verifikasi data"})
		}
		if ownerUserID != loggedInUserID {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"success": false, "message": "Akses ditolak. Anda bukan pemilik data ini."})
		}
	}

	err = s.Repo.RestorePekerjaanByID(pekerjaanID)
	if err != nil {
		if err == sql.ErrNoRows {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"success": false, "message": "Data pekerjaan alumni tidak ditemukan"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": "Gagal mengembalikan data pekerjaan alumni: " + err.Error()})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Data pekerjaan alumni berhasil dikembalikan",
	})
}

func (s *PekerjaanService) HardDeletedPekerjaanByID(c *fiber.Ctx) error {
	pekerjaanID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "message": "ID pekerjaan tidak valid"})
	}

	loggedInUserID := c.Locals("user_id").(int)
	loggedInUserRole := c.Locals("role").(string)

	if loggedInUserRole != "admin" {
		ownerUserID, err := s.Repo.GetOwnerIDByPekerjaanID(pekerjaanID)
		if err != nil {
			if err == sql.ErrNoRows {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"success": false, "message": "Data pekerjaan tidak ditemukan"})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": "Gagal verifikasi data"})
		}
		if ownerUserID != loggedInUserID {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"success": false, "message": "Akses ditolak. Anda bukan pemilik data ini."})
		}
	}

	err = s.Repo.HardDeletedPekerjaanByID(pekerjaanID)
	if err != nil {
		if err == sql.ErrNoRows {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"success": false, "message": "Data pekerjaan alumni tidak ditemukan"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "message": "Gagal hard delete data pekerjaan alumni: " + err.Error()})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Data pekerjaan alumni berhasil di hard delete",
	})
}