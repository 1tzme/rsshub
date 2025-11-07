package models

import (
	"time"
)

type Article struct {
	ID          string
	FeedID      string
	Title       string
	Link        string
	Description string
	PublishedAt time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Feed struct {
	ID        string
	Name      string
	URL       string
	CreatedAt time.Time
	UpdatedAt time.Time
}
