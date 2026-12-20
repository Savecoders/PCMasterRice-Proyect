// Package application orchestrates verified-buyer product reviews and Q&A.
package application

import (
	"context"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/reviews/domain"
)

// Review is the PII-free public representation of a verified purchase review.
type Review struct {
	ID               int64  `json:"id"`
	Rating           int    `json:"rating"`
	Title            string `json:"title"`
	Body             string `json:"body"`
	AuthorLabel      string `json:"authorLabel"`
	VerifiedPurchase bool   `json:"verifiedPurchase"`
	CreatedAt        string `json:"createdAt"`
}

// Question is the PII-free public representation of a customer product question.
type Question struct {
	ID          int64   `json:"id"`
	Question    string  `json:"question"`
	Answer      *string `json:"answer"`
	AuthorLabel string  `json:"authorLabel"`
	CreatedAt   string  `json:"createdAt"`
	AnsweredAt  *string `json:"answeredAt"`
}

// Community aggregates verified reviews, questions, and viewer eligibility for a SKU.
type Community struct {
	SKU               string     `json:"sku"`
	ReviewCount       int        `json:"reviewCount"`
	AverageRating     *float64   `json:"averageRating"`
	ViewerCanReview   bool       `json:"viewerCanReview"`
	ViewerHasReviewed bool       `json:"viewerHasReviewed"`
	Reviews           []Review   `json:"reviews"`
	Questions         []Question `json:"questions"`
}

// Repository persists and queries verified reviews and questions.
type Repository interface {
	GetCommunity(ctx context.Context, sku, viewerOwner string) (Community, error)
	CreateReview(ctx context.Context, owner, sku string, rating int, title, body string) (Review, error)
	DeleteReview(ctx context.Context, owner, sku string) error
	CreateQuestion(ctx context.Context, owner, sku, question string) (Question, error)
}

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) GetCommunity(ctx context.Context, sku, viewerOwner string) (Community, error) {
	if !domain.ValidSKU(sku) {
		return Community{}, domain.ErrInvalidRequest
	}
	if viewerOwner != "" && !domain.ValidOwner(viewerOwner) {
		viewerOwner = ""
	}
	c, err := s.repo.GetCommunity(ctx, sku, viewerOwner)
	if err != nil {
		return Community{}, err
	}
	if c.Reviews == nil {
		c.Reviews = []Review{}
	}
	if c.Questions == nil {
		c.Questions = []Question{}
	}
	return c, nil
}

func (s *Service) CreateReview(ctx context.Context, owner, sku string, rating int, rawTitle, rawBody string) (Review, error) {
	title, body, err := domain.ValidateReviewInput(owner, sku, rating, rawTitle, rawBody)
	if err != nil {
		return Review{}, err
	}
	return s.repo.CreateReview(ctx, owner, sku, rating, title, body)
}

func (s *Service) DeleteReview(ctx context.Context, owner, sku string) error {
	if !domain.ValidOwner(owner) || !domain.ValidSKU(sku) {
		return domain.ErrInvalidRequest
	}
	return s.repo.DeleteReview(ctx, owner, sku)
}

func (s *Service) CreateQuestion(ctx context.Context, owner, sku, rawQuestion string) (Question, error) {
	question, err := domain.ValidateQuestionInput(owner, sku, rawQuestion)
	if err != nil {
		return Question{}, err
	}
	return s.repo.CreateQuestion(ctx, owner, sku, question)
}
