package ports

import "context"

type FeedStorage interface {
	AddFeed(ctx context.Context, name, url string) error
	ListFeeds(ctx context.Context) ([]Feed, error)
	DeleteFeed(ctx context.Context, name string) error
}

type ArticleStorage interface {
	SaveArticles(ctx context.Context, feedID int64, articles []Article) error
	GetArticles(ctx context.Context, feedName string, limit int) ([]Article, error)
}
