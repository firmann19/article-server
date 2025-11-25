package router

import (
	"article-server/internal/handler"
	"article-server/internal/service"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter(articleService service.ArticleService) *gin.Engine {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"}, // ganti dengan domain frontend untuk production
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.Static("/uploads", "./uploads")

	articleHandler := handler.NewArticleHandler(articleService)

	api := r.Group("/api")
	{
		api.GET("/articles", articleHandler.GetAllArticles)
		api.GET("/articles/:id", articleHandler.GetArticleByID)
		api.GET("/articles/slug/:slug", articleHandler.GetArticleBySlug)

		api.POST("/articles", articleHandler.CreateArticle)
		api.PUT("/articles/:id", articleHandler.UpdateArticle)
		api.DELETE("/articles/:id", articleHandler.DeleteArticle)
	}

	return r
}
