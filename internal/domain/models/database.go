package models

import "time"

type Article struct {
	ID          int64
	FeedID      int64
	Title       string
	Link        string
	Description string
	PublishedAt time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Feed struct {
	ID        int64
	Name      string
	URL       string
	CreatedAt time.Time
	UpdatedAt time.Time
}
