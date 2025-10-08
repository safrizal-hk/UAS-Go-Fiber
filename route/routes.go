package route

import (
    "database/sql"
    // "praktikum5/app/handler" // 1. Hapus import handler
    "praktikum5/middleware"
    "praktikum5/app/repository"
    "praktikum5/app/service"

    "github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App, db *sql.DB) {
    alumniRepo := &repository.AlumniRepository{DB: db}
    pekerjaanRepo := &repository.PekerjaanRepository{DB: db}
    authRepo := &repository.AuthRepository{DB: db} 

    alumniService := &service.AlumniService{Repo: alumniRepo}
    pekerjaanService := &service.PekerjaanService{Repo: pekerjaanRepo}
    authService := &service.AuthService{Repo: authRepo}

    api := app.Group("/api")

    api.Post("/login", authService.Login)

    protected := api.Group("", middleware.AuthRequired())

    alumni := protected.Group("/alumni")
    alumni.Get("/", alumniService.GetAllAlumni)
    alumni.Get("/non", alumniService.GetAllNonAlumni)
    alumni.Get("/:id", alumniService.GetAlumniByID)
    alumni.Post("/", middleware.AdminOnly(), alumniService.CreateAlumni)
    alumni.Put("/:id", middleware.AdminOnly(), alumniService.UpdateAlumni)
    alumni.Delete("/:id", middleware.AdminOnly(), alumniService.DeleteAlumni)
    alumni.Get("/angkatan/:angkatan", alumniService.GetAlumniByAngkatan)

    pekerjaan := protected.Group("/pekerjaan")
    pekerjaan.Get("/", pekerjaanService.GetAllPekerjaanWithParams)
    pekerjaan.Get("/isdeleted", middleware.AdminOnly(), pekerjaanService.GetAllSoftDeletedPekerjaan)
    // pekerjaan.Get("/isdeleted", middleware.AuthRequired(), pekerjaanService.GetAllSoftDeletedPekerjaan)
    pekerjaan.Get("/:id", pekerjaanService.GetPekerjaanByID)
    pekerjaan.Get("/alumni/:alumni_id", middleware.AdminOnly(), pekerjaanService.GetPekerjaanByAlumniID)
    pekerjaan.Post("/", middleware.AdminOnly(), pekerjaanService.CreatePekerjaan)
    pekerjaan.Put("/:id", middleware.AdminOnly(), pekerjaanService.UpdatePekerjaan)
    pekerjaan.Delete("/:id", middleware.AdminOnly(), pekerjaanService.DeletePekerjaan)
    // pekerjaan.Delete("/softdelete/:id", middleware.AdminOnly(), pekerjaanService.SoftDeletePekerjaanByID)
    pekerjaan.Delete("/softdelete/:id", pekerjaanService.SoftDeletePekerjaanByID)
    // pekerjaan.Put("/restore/:id", middleware.AdminOnly(), pekerjaanService.RestorePekerjaanByID)
    pekerjaan.Put("/restore/:id", pekerjaanService.RestorePekerjaanByID)
    pekerjaan.Delete("/harddeleted/:id", pekerjaanService.HardDeletedPekerjaanByID)

}