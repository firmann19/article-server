package models

import "time"

type Photo struct {
	ID        uint      `gorm:"primaryKey"`
	ArticleID uint      `json:"article_id"`
	URL       string    `json:"url"`
	Alt       string    `json:"alt"`
	CreatedAt time.Time
}
