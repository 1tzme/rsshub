package postgres

import	"github.com/jackc/pgx/v5/pgxpool"

type PostgresStorage struct {
	pool *pgxpool.Pool
}

func NewPostgresStorage(pool *pgxpool.Pool) *PostgresStorage{
	return &PostgresStorage{
		pool: pool,
	}
}