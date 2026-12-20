package collection

import (
	"context"
	"strings"
)

type Service struct {
	repository *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repository: repo,
	}
}

type UpdateCollectionRequest struct {
	Title          *string         `json:"title"`
	Description    *string         `json:"description"`
	LearningMethod *LearningMethod `json:"learning_method"`
}

func (s *Service) Create(ctx context.Context, c Collection) (Collection, error) {
	if err := c.Validate(); err != nil {
		return Collection{}, err
	}

	c.UserID = 1
	c.Title = strings.TrimSpace(c.Title)
	c.Description = strings.TrimSpace(c.Description)

	c, err := s.repository.Create(ctx, c)
	if err != nil {
		return Collection{}, err
	}

	return c, nil
}

func (s *Service) List(ctx context.Context, userID int64) ([]Collection, error) {
	return s.repository.List(ctx, userID)
}

func (s *Service) GetByID(ctx context.Context, userID int64, id int64) (Collection, error) {
	return s.repository.GetByID(ctx, userID, id)
}

func (s *Service) Update(ctx context.Context, ucr UpdateCollectionRequest, id int64, userID int64) error {
	t := ucr.Title
	if t != nil {
		trimmed := strings.TrimSpace(*t)
		if trimmed == "" {
			return ErrInvalidCollectionTitle
		}
		t = &trimmed
	}

	d := ucr.Description
	lm := ucr.LearningMethod
	if lm != nil {
		if err := lm.validate(); err != nil {
			return err
		}
	}
	return s.repository.Update(ctx, t, d, lm, id, userID)
}

func (s *Service) Delete(ctx context.Context, userID int64, id int64) error {
	return s.repository.Delete(ctx, userID, id)
}
