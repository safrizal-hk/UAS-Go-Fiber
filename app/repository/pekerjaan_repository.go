package repository

import (
	"database/sql"
	"praktikum5/app/model"
	"time"
	"fmt"
)

type PekerjaanRepository struct {
	DB *sql.DB
}

func (r *PekerjaanRepository) GetAllPekerjaan() ([]model.PekerjaanAlumni, error) {
	rows, err := r.DB.Query("SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja, status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at FROM pekerjaan_alumni ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pekerjaanList []model.PekerjaanAlumni
	for rows.Next() {
		var p model.PekerjaanAlumni
		if err := rows.Scan(&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan, &p.BidangIndustri, &p.LokasiKerja, &p.GajiRange, &p.TanggalMulaiKerja, &p.TanggalSelesaiKerja, &p.StatusPekerjaan, &p.DeskripsiPekerjaan, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		pekerjaanList = append(pekerjaanList, p)
	}
	return pekerjaanList, nil
}

func (r *PekerjaanRepository) GetPekerjaanByID(id int) (*model.PekerjaanAlumni, error) {
	var p model.PekerjaanAlumni
	err := r.DB.QueryRow("SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja, status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at FROM pekerjaan_alumni WHERE id = $1", id).Scan(&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan, &p.BidangIndustri, &p.LokasiKerja, &p.GajiRange, &p.TanggalMulaiKerja, &p.TanggalSelesaiKerja, &p.StatusPekerjaan, &p.DeskripsiPekerjaan, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PekerjaanRepository) GetPekerjaanByAlumniID(alumniID int) ([]model.PekerjaanAlumni, error) {
	rows, err := r.DB.Query("SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja, status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at FROM pekerjaan_alumni WHERE alumni_id = $1 ORDER BY tanggal_mulai_kerja DESC", alumniID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pekerjaanList []model.PekerjaanAlumni
	for rows.Next() {
		var p model.PekerjaanAlumni
		if err := rows.Scan(&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan, &p.BidangIndustri, &p.LokasiKerja, &p.GajiRange, &p.TanggalMulaiKerja, &p.TanggalSelesaiKerja, &p.StatusPekerjaan, &p.DeskripsiPekerjaan, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		pekerjaanList = append(pekerjaanList, p)
	}
	return pekerjaanList, nil
}

func (r *PekerjaanRepository) CreatePekerjaan(p *model.PekerjaanAlumni) (int, error) {
	var id int
	err := r.DB.QueryRow(
		`INSERT INTO pekerjaan_alumni (alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja, status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at) 
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING id`,
		p.AlumniID, p.NamaPerusahaan, p.PosisiJabatan, p.BidangIndustri, p.LokasiKerja, p.GajiRange, p.TanggalMulaiKerja, p.TanggalSelesaiKerja, p.StatusPekerjaan, p.DeskripsiPekerjaan, time.Now(), time.Now(),
	).Scan(&id)
	return id, err
}

func (r *PekerjaanRepository) UpdatePekerjaan(id int, p *model.PekerjaanAlumni) (int64, error) {
	result, err := r.DB.Exec(
		`UPDATE pekerjaan_alumni SET nama_perusahaan = $1, posisi_jabatan = $2, bidang_industri = $3, lokasi_kerja = $4, gaji_range = $5, tanggal_mulai_kerja = $6, tanggal_selesai_kerja = $7, status_pekerjaan = $8, deskripsi_pekerjaan = $9, updated_at = $10 
		 WHERE id = $11`,
		p.NamaPerusahaan, p.PosisiJabatan, p.BidangIndustri, p.LokasiKerja, p.GajiRange, p.TanggalMulaiKerja, p.TanggalSelesaiKerja, p.StatusPekerjaan, p.DeskripsiPekerjaan, time.Now(), id,
	)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (r *PekerjaanRepository) DeletePekerjaan(id int) (int64, error) {
	result, err := r.DB.Exec("DELETE FROM pekerjaan_alumni WHERE id = $1", id)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// GetAllPekerjaanWithParams mengambil data pekerjaan dengan pagination, sort, dan search
func (r *PekerjaanRepository) GetAllPekerjaanWithParams(search, sortBy, order string, limit, offset int) ([]model.PekerjaanAlumni, error) {
	var pekerjaanList []model.PekerjaanAlumni
	query := fmt.Sprintf(`
		SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja, status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at 
		FROM pekerjaan_alumni
		WHERE (nama_perusahaan ILIKE $1 OR posisi_jabatan ILIKE $1 OR bidang_industri ILIKE $1) AND is_deleted = false
		ORDER BY %s %s 
		LIMIT $2 OFFSET $3`, sortBy, order)
	
	rows, err := r.DB.Query(query, "%"+search+"%", limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var p model.PekerjaanAlumni
		if err := rows.Scan(&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan, &p.BidangIndustri, &p.LokasiKerja, &p.GajiRange, &p.TanggalMulaiKerja, &p.TanggalSelesaiKerja, &p.StatusPekerjaan, &p.DeskripsiPekerjaan, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		pekerjaanList = append(pekerjaanList, p)
	}
	return pekerjaanList, nil
}

// CountPekerjaan menghitung total data pekerjaan untuk pagination berdasarkan filter pencarian
func (r *PekerjaanRepository) CountPekerjaan(search string) (int, error) {
	var total int
	query := `
		SELECT COUNT(*) FROM pekerjaan_alumni
		WHERE nama_perusahaan ILIKE $1 OR posisi_jabatan ILIKE $1 OR bidang_industri ILIKE $1`
	
	err := r.DB.QueryRow(query, "%"+search+"%").Scan(&total)
	if err != nil {
		return 0, err
	}
	return total, nil
}

// // GetOwnerIDByPekerjaanID digunakan untuk mengambil user_id dari pemilik data pekerjaan
// func (r *PekerjaanRepository) GetOwnerIDByPekerjaanID(pekerjaanID int) (int, error) {
//     var ownerUserID int
//     // Query dengan JOIN untuk menemukan user_id dari pekerjaan_id
//     query := `SELECT a.user_id 
//               FROM pekerjaan_alumni pa
//               JOIN alumni a ON pa.alumni_id = a.id
//               WHERE pa.id = $1`

//     err := r.DB.QueryRow(query, pekerjaanID).Scan(&ownerUserID)
//     return ownerUserID, err
// }

// file: app/repository/pekerjaan_repository.go

func (r *PekerjaanRepository) GetOwnerIDByPekerjaanID(pekerjaanID int) (int, error) {
	var ownerUserID int
	query := `
		SELECT u.id
		FROM pekerjaan_alumni pa
		JOIN users u ON pa.alumni_id = u.alumni_id
		WHERE pa.id = $1`

	err := r.DB.QueryRow(query, pekerjaanID).Scan(&ownerUserID)
	if err != nil {
		return 0, err
	}

	return ownerUserID, nil
}

func (r *PekerjaanRepository) SoftDeletePekerjaanByID(id int) error {
	query := "UPDATE pekerjaan_alumni SET is_deleted = true WHERE id = $1" 
	result, err := r.DB.Exec(query, id)
	if err != nil {
		return err
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	
	if rowsAffected == 0 {
		return sql.ErrNoRows 
	}
	
	return nil
}

func (r *PekerjaanRepository) GetSoftDeletedPekerjaanByAlumniID(alumniID int) ([]model.PekerjaanAlumni, error) {
    var pekerjaanList []model.PekerjaanAlumni
    query := `
        SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja, status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at 
        FROM pekerjaan_alumni
        WHERE is_deleted = true AND alumni_id = $1` // Tambahkan filter alumni_id
    
    rows, err := r.DB.Query(query, alumniID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    for rows.Next() {
        var p model.PekerjaanAlumni
        if err := rows.Scan(&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan, &p.BidangIndustri, &p.LokasiKerja, &p.GajiRange, &p.TanggalMulaiKerja, &p.TanggalSelesaiKerja, &p.StatusPekerjaan, &p.DeskripsiPekerjaan, &p.CreatedAt, &p.UpdatedAt); err != nil {
            return nil, err
        }
        pekerjaanList = append(pekerjaanList, p)
    }
    return pekerjaanList, nil
}

func (r *PekerjaanRepository) GetAllSoftDeletedPekerjaan() ([]model.PekerjaanAlumni, error) {
    var pekerjaanList []model.PekerjaanAlumni
    query := `
        SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja, status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at 
        FROM pekerjaan_alumni
        WHERE is_deleted = true`
    
    rows, err := r.DB.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    for rows.Next() {
        var p model.PekerjaanAlumni
        if err := rows.Scan(&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan, &p.BidangIndustri, &p.LokasiKerja, &p.GajiRange, &p.TanggalMulaiKerja, &p.TanggalSelesaiKerja, &p.StatusPekerjaan, &p.DeskripsiPekerjaan, &p.CreatedAt, &p.UpdatedAt); err != nil {
            return nil, err
        }
        pekerjaanList = append(pekerjaanList, p)
    }
    return pekerjaanList, nil
}

func (r *PekerjaanRepository) RestorePekerjaanByID(id int) error {
	query := "UPDATE pekerjaan_alumni SET is_deleted = false WHERE id = $1"
	result, err := r.DB.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *PekerjaanRepository) HardDeletedPekerjaanByID(id int) error {
	query := "DELETE FROM pekerjaan_alumni WHERE id = $1 AND is_deleted = true"
	result, err := r.DB.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
