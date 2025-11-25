package service

import (
	"errors"
	"fmt"
	"time"

	"article-server/internal/dto"
	"article-server/internal/models"
	"article-server/internal/repository"
	"article-server/internal/utils"

	"gorm.io/gorm"
)

type ArticleService interface {
	CreateArticle(input dto.CreateArticleInput) (*models.Article, error)
	UpdateArticle(id uint, input dto.UpdateArticleInput) (*models.Article, error)
	GetAllArticles() ([]models.Article, error)
	GetArticleByID(id uint) (*models.Article, error)
	GetArticleBySlug(slug string) (*models.Article, error)
	DeleteArticle(id uint) error
}

type articleService struct {
	db          *gorm.DB
	articleRepo repository.ArticleRepository
	photoRepo   repository.PhotoRepository
}

func NewArticleService(db *gorm.DB, articleRepo repository.ArticleRepository, photoRepo repository.PhotoRepository) ArticleService {
	return &articleService{
		db:          db,
		articleRepo: articleRepo,
		photoRepo:   photoRepo,
	}
}

func (s *articleService) ensureUniqueSlug(base string, excludeID uint) (string, error) {
	slug := base
	counter := 1

	for {
		existing, err := s.articleRepo.FindBySlug(slug)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return slug, nil
			}
			return "", err
		}

		if excludeID > 0 && existing.ID == excludeID {
			return slug, nil
		}

		slug = fmt.Sprintf("%s-%d", base, counter)
		counter++
	}
}

func (s *articleService) CreateArticle(input dto.CreateArticleInput) (*models.Article, error) {
	if input.Title == "" {
		return nil, errors.New("title is required")
	}
	if input.Content == "" {
		return nil, errors.New("content is required")
	}

	baseSlug := utils.GenerateSlug(input.Title)
	uniqueSlug, err := s.ensureUniqueSlug(baseSlug, 0)
	if err != nil {
		return nil, err
	}

	var publishedAt time.Time
	if input.PublishedAt != nil {
		publishedAt = *input.PublishedAt
	} else {
		publishedAt = time.Now()
	}

	article := &models.Article{
		Title:       input.Title,
		Summary:     input.Summary,
		Content:     input.Content,
		Slug:        uniqueSlug,
		PublishedAt: publishedAt,
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
			if err := s.articleRepo.CreateWithTx(tx, article); err != nil {
				return err
			}

			for _, url := range input.PhotoURLs {
				photo := models.Photo{
					ArticleID: article.ID,
					URL:       url,
					Alt:       article.Title,
				}
				if err := s.photoRepo.AddWithTx(tx, &photo); err != nil {
					return err
				}
			}

			return nil
		})

		if err != nil {
			return nil, err
		}

		fullArticle, err := s.articleRepo.FindByID(article.ID)
		if err != nil {
			return nil, err
		}

		return fullArticle, nil

}

func (s *articleService) UpdateArticle(id uint, input dto.UpdateArticleInput) (*models.Article, error) {
	article, err := s.articleRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if input.Title != "" && input.Title != article.Title {
		article.Title = input.Title
		baseSlug := utils.GenerateSlug(input.Title)
		uniqueSlug, err := s.ensureUniqueSlug(baseSlug, article.ID)
		if err != nil {
			return nil, err
		}
		article.Slug = uniqueSlug
	}

	if input.Summary != "" {
		article.Summary = input.Summary
	}

	if input.Content != "" {
		article.Content = input.Content
	}

	if input.PublishedAt != nil {
		article.PublishedAt = *input.PublishedAt
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.articleRepo.UpdateWithTx(tx, article); err != nil {
			return err
		}

		if len(input.PhotoURLs) > 0 {
			if err := s.photoRepo.DeleteByArticleWithTx(tx, article.ID); err != nil {
				return err
			}

			for _, url := range input.PhotoURLs {
				photo := models.Photo{
					ArticleID: article.ID,
					URL:       url,
					Alt:       article.Title,
				}
				if err := s.photoRepo.AddWithTx(tx, &photo); err != nil {
					return err
				}
			}
		}

		return nil
	})

	fullArticle, err := s.articleRepo.FindByID(article.ID)
	if err != nil {
		return nil, err
	}

	return fullArticle, nil

}

func (s *articleService) GetAllArticles() ([]models.Article, error) {
	return s.articleRepo.FindAll()
}

func (s *articleService) GetArticleByID(id uint) (*models.Article, error) {
	return s.articleRepo.FindByID(id)
}

func (s *articleService) GetArticleBySlug(slug string) (*models.Article, error) {
	return s.articleRepo.FindBySlug(slug)
}

func (s *articleService) DeleteArticle(id uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.photoRepo.DeleteByArticleWithTx(tx, id); err != nil {
			return err
		}
		if err := s.articleRepo.DeleteWithTx(tx, id); err != nil {
			return err
		}
		return nil
	})
}
