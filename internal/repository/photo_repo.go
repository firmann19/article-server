package repository

import (
	"article-server/internal/models"

	"gorm.io/gorm"
)

type PhotoRepository interface {
	Add(photo *models.Photo) error
	AddWithTx(tx *gorm.DB, photo *models.Photo) error

	FindByArticle(articleID uint) ([]models.Photo, error)
	Delete(photoID uint) error
	DeleteWithTx(tx *gorm.DB, photoID uint) error

	DeleteByArticle(articleID uint) error
	DeleteByArticleWithTx(tx *gorm.DB, articleID uint) error
}

type photoRepo struct {
	db *gorm.DB
}

func NewPhotoRepository(db *gorm.DB) PhotoRepository {
	return &photoRepo{db: db}
}

func (r *photoRepo) Add(photo *models.Photo) error {
	return r.db.Create(photo).Error
}

func (r *photoRepo) AddWithTx(tx *gorm.DB, photo *models.Photo) error {
	return tx.Create(photo).Error
}

func (r *photoRepo) FindByArticle(articleID uint) ([]models.Photo, error) {
	var photos []models.Photo
	err := r.db.Where("article_id = ?", articleID).Find(&photos).Error
	return photos, err
}

func (r *photoRepo) Delete(photoID uint) error {
	return r.db.Delete(&models.Photo{}, photoID).Error
}

func (r *photoRepo) DeleteWithTx(tx *gorm.DB, photoID uint) error {
	return tx.Delete(&models.Photo{}, photoID).Error
}

func (r *photoRepo) DeleteByArticle(articleID uint) error {
	return r.db.Where("article_id = ?", articleID).Delete(&models.Photo{}).Error
}

func (r *photoRepo) DeleteByArticleWithTx(tx *gorm.DB, articleID uint) error {
	return tx.Where("article_id = ?", articleID).Delete(&models.Photo{}).Error
}
