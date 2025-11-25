package main

import (
	"log"

	"article-server/internal/config"
	"article-server/internal/db"
	"article-server/internal/models"
	"article-server/internal/repository"
	"article-server/internal/service"
	"article-server/internal/router"
)

func main() {
	cfg := config.LoadConfig()

	database, err := db.Connect(cfg)
	if err != nil {
		log.Fatal("❌ Failed to connect to PostgreSQL:", err)
	}
	log.Println("✅ Connected to PostgreSQL")

	err = database.AutoMigrate(&models.Article{}, &models.Photo{})
	if err != nil {
		log.Fatal("❌ Failed to migrate database:", err)
	}
	log.Println("✅ Database migrated successfully")

	articleRepo := repository.NewArticleRepository(database)
	photoRepo := repository.NewPhotoRepository(database)

	articleService := service.NewArticleService(database, articleRepo, photoRepo)

	r := router.SetupRouter(articleService)

	addr := ":" + cfg.AppPort
	log.Println("🚀 Server running at http://localhost" + addr)
	r.Run(addr)
}
