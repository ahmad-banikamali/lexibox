package collection

import (
	"errors"
	"strings"
	"time"
)

type Collection struct {
	ID             int64          `json:"id"`
	UserID         int64          `json:"user_id"`
	Title          string         `json:"title"`
	Description    string         `json:"description"`
	LearningMethod LearningMethod `json:"learning_method"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

var ErrInvalidCollectionTitle = errors.New("invalid collection title")
var ErrInvalidCollectionLearningMethod = errors.New("invalid collection learning method")

func (c Collection) Validate() error {
	if strings.TrimSpace(c.Title) == "" {
		return ErrInvalidCollectionTitle
	}
	if err := c.LearningMethod.validate(); err != nil {
		return err
	}
	return nil
}

type LearningMethod string

func (e LearningMethod) validate() error {
	switch e {
	case Leitner, Tick8:
		return nil
	default:
		return ErrInvalidCollectionLearningMethod

	}
}

const (
	Tick8   LearningMethod = "tick8"
	Leitner LearningMethod = "leitner"
)
