package collection

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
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

func (r *Repository) List(ctx context.Context, userID int64) ([]Collection, error) {
	q := `
			SELECT id, user_id, title, description, learning_method, created_at, updated_at FROM collections WHERE user_id = $1;
		`
	rows, err := r.db.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var collections = make([]Collection, 0)
	for rows.Next() {
		var c Collection
		err := rows.Scan(&c.ID, &c.UserID, &c.Title, &c.Description, &c.LearningMethod, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, err
		}
		collections = append(collections, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return collections, nil
}

var ErrCollectionNotFound = errors.New("collection not found")

func (r *Repository) GetByID(ctx context.Context, userID int64, id int64) (Collection, error) {
	q := `
			SELECT id, user_id, title, description, learning_method, created_at, updated_at FROM collections WHERE id = $1 AND user_id = $2;
		`
	var c Collection
	err := r.db.QueryRowContext(ctx, q, id, userID).Scan(
		&c.ID,
		&c.UserID,
		&c.Title,
		&c.Description,
		&c.LearningMethod,
		&c.CreatedAt,
		&c.UpdatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Collection{}, ErrCollectionNotFound
		}
		return Collection{}, err
	}
	return c, nil
}

var ErrNoFieldToUpdate = errors.New("no field to update")

func (r *Repository) Update(ctx context.Context, title *string, description *string, lm *LearningMethod, id int64, userID int64) error {
	params := make([]any, 0)
	qb := strings.Builder{}

	qb.WriteString("UPDATE collections SET ")
	if description != nil {
		params = append(params, *description)
		qb.WriteString(fmt.Sprintf("description = $%d", len(params)))
	}
	if lm != nil {
		if len(params) > 0 {
			qb.WriteString(",")
		}
		params = append(params, *lm)
		qb.WriteString(fmt.Sprintf("learning_method = $%d", len(params)))
	}
	if title != nil {
		if len(params) > 0 {
			qb.WriteString(",")
		}
		params = append(params, *title)
		qb.WriteString(fmt.Sprintf("title = $%d", len(params)))
	}
	if len(params) == 0 {
		return ErrNoFieldToUpdate
	}
	qb.WriteString(", updated_at = now()")

	params = append(params, id)
	qb.WriteString(fmt.Sprintf(" WHERE id = $%d", len(params)))
	params = append(params, userID)
	qb.WriteString(fmt.Sprintf(" AND user_id = $%d", len(params)))

	q := qb.String()

	res, err := r.db.ExecContext(ctx, q, params...)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrCollectionNotFound
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, userID int64, id int64) error {
	q := `DELETE FROM collections WHERE id = $1 AND user_id = $2;`
	res, err := r.db.ExecContext(ctx, q, id, userID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrCollectionNotFound
	}
	return nil
}
