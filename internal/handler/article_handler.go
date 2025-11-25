package handler

import (
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"article-server/internal/dto"
	"article-server/internal/service"
	"article-server/internal/utils"

	"github.com/gin-gonic/gin"
)

type ArticleHandler struct {
	articleService service.ArticleService
}

func NewArticleHandler(articleService service.ArticleService) *ArticleHandler {
	return &ArticleHandler{articleService: articleService}
}

func (h *ArticleHandler) CreateArticle(c *gin.Context) {
	var input dto.CreateArticleInput

	input.Title = c.PostForm("title")
	input.Summary = c.PostForm("summary")
	input.Content = c.PostForm("content")

	if p := c.PostForm("published_at"); p != "" {
		t, _ := time.Parse(time.RFC3339, p)
		input.PublishedAt = &t
	}

	form, err := c.MultipartForm()
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "Invalid multipart form")
		return
	}

	files := form.File["photos[]"]

	for _, file := range files {
		filename := time.Now().Format("20060102150405") + "_" + filepath.Base(file.Filename)
		savePath := "./uploads/" + filename

		if err := c.SaveUploadedFile(file, savePath); err != nil {
			utils.Error(c, http.StatusInternalServerError, "Failed to upload image")
			return
		}

		input.PhotoURLs = append(input.PhotoURLs, "/uploads/"+filename)
	}

	article, err := h.articleService.CreateArticle(input)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.Created(c, "Article created successfully", article)
}

func (h *ArticleHandler) UpdateArticle(c *gin.Context) {
	id := parseID(c.Param("id"))

	var input dto.UpdateArticleInput
	input.Title = c.PostForm("title")
	input.Summary = c.PostForm("summary")
	input.Content = c.PostForm("content")

	if p := c.PostForm("published_at"); p != "" {
		t, _ := time.Parse(time.RFC3339, p)
		input.PublishedAt = &t
	}

	form, _ := c.MultipartForm()
	if form != nil {
		files := form.File["photos[]"]

		for _, file := range files {
			filename := time.Now().Format("20060102150405") + "_" + filepath.Base(file.Filename)
			savePath := "./uploads/" + filename
			c.SaveUploadedFile(file, savePath)

			input.PhotoURLs = append(input.PhotoURLs, "/uploads/"+filename)
		}
	}

	article, err := h.articleService.UpdateArticle(id, input)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.Success(c, "Article updated successfully", article)
}

func (h *ArticleHandler) GetAllArticles(c *gin.Context) {
	articles, err := h.articleService.GetAllArticles()
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.Success(c, "List of articles", articles)
}

func (h *ArticleHandler) GetArticleByID(c *gin.Context) {
	id := parseID(c.Param("id"))
	article, err := h.articleService.GetArticleByID(id)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "Article not found")
		return
	}

	utils.Success(c, "Article found", article)
}

func (h *ArticleHandler) GetArticleBySlug(c *gin.Context) {
	slug := c.Param("slug")
	article, err := h.articleService.GetArticleBySlug(slug)
	if err != nil {
		utils.Error(c, http.StatusNotFound, "Article not found")
		return
	}

	utils.Success(c, "Article found", article)
}

func (h *ArticleHandler) DeleteArticle(c *gin.Context) {
	id := parseID(c.Param("id"))
	if err := h.articleService.DeleteArticle(id); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.Success(c, "Article deleted", nil)
}

func parseID(id string) uint {
	var parsed uint
	fmt.Sscan(id, &parsed)
	return parsed
}
