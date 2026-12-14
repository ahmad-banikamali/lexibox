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
