package database

import (
	"fmt"
	"log"
	"os"
	"portfolio_kurnia/models"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	var err error

	// Coba load .env jika ada (akan diabaikan jika tidak ada file .env, misal saat di Vercel)
	_ = godotenv.Load()

	// Kita ambil dari Environment Variable
	dsn := os.Getenv("DATABASE_URL")

	if dsn == "" {
		log.Fatal("DATABASE_URL environment variable is not set")
	}

	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	fmt.Println("Database connection successfully opened")

	// Migrasi skema dijalankan di background, BUKAN sinkron di sini.
	// Alasannya: AutoMigrate 10 model ke TiDB Singapore butuh puluhan
	// detik (tiap query information_schema ~450ms dari region Vercel AS),
	// sementara Vercel mematikan server yang tidak mulai listen dalam
	// 30 detik — itulah penyebab 500 FUNCTION_INVOCATION_FAILED di
	// deployment ("server did not start listening within 30s"). Tabel
	// sudah ada dari migrasi sebelumnya, jadi request tetap bisa
	// dilayani selama migrasi background berjalan.
	go migrateSchema()
}

// migrateSchema menjalankan AutoMigrate + backfill di background.
// Sengaja tidak memakai log.Fatal di sini: kegagalan migrasi tidak
// boleh mematikan server yang sudah listen.
func migrateSchema() {
	// Migrate the schema (otomatis buat tabel jika belum ada)
	importedModels := []interface{}{
		&models.BlogPost{}, &models.Project{}, &models.ProjectImage{}, &models.Admin{},
		&models.SiteSetting{}, &models.MenuLink{}, &models.ContactMessage{},
		&models.Experience{}, &models.Credential{}, &models.Testimonial{},
	}
	if err := DB.AutoMigrate(importedModels...); err != nil {
		log.Println("Failed to migrate database:", err)
		return
	}
	fmt.Println("Database migrated")

	backfillProjectSlugs()
	// Seeder dinonaktifkan: isi data manual dari database.
	// SeedProjectsIfEmpty()
	// SeedExperienceIfEmpty()
}

// backfillProjectSlugs mengisi slug kosong pada data project lama
// supaya link /projects/:slug tetap berfungsi.
func backfillProjectSlugs() {
	var projects []models.Project
	if err := DB.Where("slug = '' OR slug IS NULL").Find(&projects).Error; err != nil {
		log.Println("Skip slug backfill:", err)
		return
	}
	for _, p := range projects {
		slug := models.Slugify(p.Title)
		if slug == "untitled" {
			slug = fmt.Sprintf("project-%d", p.ID)
		}
		// Pastikan unik
		var count int64
		DB.Model(&models.Project{}).Where("slug = ? AND id <> ?", slug, p.ID).Count(&count)
		if count > 0 {
			slug = fmt.Sprintf("%s-%d", slug, p.ID)
		}
		if err := DB.Model(&models.Project{}).Where("id = ?", p.ID).Update("slug", slug).Error; err != nil {
			log.Println("Slug backfill gagal:", err)
		}
	}
	if len(projects) > 0 {
		fmt.Printf("Slug project diperbarui: %d\n", len(projects))
	}
}
