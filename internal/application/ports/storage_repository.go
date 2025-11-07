package ports

import (
	"context"

	"rsshub/internal/domain/models"
)

type FeedStorage interface {
	AddFeed(ctx context.Context, name, url string) error
	ListFeeds(ctx context.Context) ([]models.Feed, error)
	DeleteFeed(ctx context.Context, name string) error
}

type ArticleStorage interface {
	SaveArticles(ctx context.Context, feedID int64, articles []models.Article) error
	GetArticles(ctx context.Context, feedName string, limit int) ([]models.Article, error)
}

// type PostgresFeedStorage struct {
// 	db *sql.DB
// }

// func (s *PostgresFeedStorage) AddFeed(ctx context.Context, name, url string) error {

// }
