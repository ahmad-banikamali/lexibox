package collection

import (
	"context"
	"database/sql"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(ctx context.Context, c Collection) (Collection, error) {
	q := `
			INSERT INTO collections (
			    user_id,
			    title,
			    description,
			    learning_method
			)
			VALUES ($1, $2, $3, $4)
			RETURNING id, created_at, updated_at;
		`
	err := r.db.QueryRowContext(ctx, q, c.UserID, c.Title, c.Description, c.LearningMethod).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return Collection{}, err
	}
	return c, nil
}
