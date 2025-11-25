package repository

import (
	"article-server/internal/models"

	"gorm.io/gorm"
)

type ArticleRepository interface {
	Create(article *models.Article) error
	CreateWithTx(tx *gorm.DB, article *models.Article) error

	FindAll() ([]models.Article, error)
	FindByID(id uint) (*models.Article, error)
	FindBySlug(slug string) (*models.Article, error)

	Update(article *models.Article) error
	UpdateWithTx(tx *gorm.DB, article *models.Article) error

	Delete(id uint) error
	DeleteWithTx(tx *gorm.DB, id uint) error
}

type articleRepo struct {
	db *gorm.DB
}

func NewArticleRepository(db *gorm.DB) ArticleRepository {
	return &articleRepo{db: db}
}

func (r *articleRepo) Create(article *models.Article) error {
	return r.db.Create(article).Error
}

func (r *articleRepo) CreateWithTx(tx *gorm.DB, article *models.Article) error {
	return tx.Create(article).Error
}

func (r *articleRepo) FindAll() ([]models.Article, error) {
	var articles []models.Article
	err := r.db.Preload("Photos").Find(&articles).Error
	return articles, err
}

func (r *articleRepo) FindByID(id uint) (*models.Article, error) {
	var article models.Article
	err := r.db.Preload("Photos").First(&article, id).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

func (r *articleRepo) FindBySlug(slug string) (*models.Article, error) {
	var article models.Article
	err := r.db.Preload("Photos").Where("slug = ?", slug).First(&article).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

func (r *articleRepo) Update(article *models.Article) error {
	return r.db.Save(article).Error
}

func (r *articleRepo) UpdateWithTx(tx *gorm.DB, article *models.Article) error {
	return tx.Save(article).Error
}

func (r *articleRepo) Delete(id uint) error {
	return r.db.Delete(&models.Article{}, id).Error
}

func (r *articleRepo) DeleteWithTx(tx *gorm.DB, id uint) error {
	return tx.Delete(&models.Article{}, id).Error
}
