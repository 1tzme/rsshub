package models

import (
	"time"

	uuid "github.com/jackc/pgx/pgtype/ext/gofrs-uuid"
)

type Article struct {
	ID          uuid.UUID
	FeedID      uuid.UUID
	Title       string
	Link        string
	Description string
	PublishedAt time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Feed struct {
	ID        uuid.UUID
	Name      string
	URL       string
	CreatedAt time.Time
	UpdatedAt time.Time
}
