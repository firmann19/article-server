package dto

import "time"

type CreateArticleInput struct {
	Title       string     `json:"title"`
	Summary     string     `json:"summary"`
	Content     string     `json:"content"`
	PublishedAt *time.Time `json:"published_at"`
	PhotoURLs   []string   `json:"photo_urls"`
}

type UpdateArticleInput struct {
	Title       string     `json:"title"`
	Summary     string     `json:"summary"`
	Content     string     `json:"content"`
	PublishedAt *time.Time `json:"published_at"`
	PhotoURLs   []string   `json:"photo_urls"`
}
