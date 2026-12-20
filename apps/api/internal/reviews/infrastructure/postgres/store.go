// Package postgres persists verified product reviews and Q&A in PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	catalog "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/catalog/application"
	app "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/reviews/application"
	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/reviews/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct{ pool *pgxpool.Pool }

var _ app.Repository = (*Store)(nil)

func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (s *Store) GetCommunity(ctx context.Context, sku, viewerOwner string) (app.Community, error) {
	var exists bool
	if err := s.pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM catalog_products WHERE sku = $1)", sku).Scan(&exists); err != nil {
		return app.Community{}, fmt.Errorf("postgres community check sku: %w", err)
	}
	if !exists {
		return app.Community{}, catalog.ErrNotFound
	}

	out := app.Community{
		SKU:       sku,
		Reviews:   []app.Review{},
		Questions: []app.Question{},
	}

	if err := s.pool.QueryRow(
		ctx,
		`SELECT count(*)::integer, round(avg(rating)::numeric, 1)::double precision
		 FROM product_reviews
		 WHERE sku = $1`,
		sku,
	).Scan(&out.ReviewCount, &out.AverageRating); err != nil {
		return app.Community{}, fmt.Errorf("postgres community aggregate reviews: %w", err)
	}

	rRows, err := s.pool.Query(
		ctx,
		`SELECT id, rating, title, body, created_at
		 FROM product_reviews
		 WHERE sku = $1
		 ORDER BY created_at DESC, id DESC
		 LIMIT 30`,
		sku,
	)
	if err != nil {
		return app.Community{}, fmt.Errorf("postgres community list reviews: %w", err)
	}
	defer rRows.Close()

	for rRows.Next() {
		var (
			r         app.Review
			createdAt time.Time
		)
		if err := rRows.Scan(&r.ID, &r.Rating, &r.Title, &r.Body, &createdAt); err != nil {
			return app.Community{}, fmt.Errorf("postgres community scan review: %w", err)
		}
		r.AuthorLabel = "Comprador verificado"
		r.VerifiedPurchase = true
		r.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		out.Reviews = append(out.Reviews, r)
	}
	if err := rRows.Err(); err != nil {
		return app.Community{}, fmt.Errorf("postgres community reviews rows: %w", err)
	}

	qRows, err := s.pool.Query(
		ctx,
		`SELECT id, question, answer, created_at, answered_at
		 FROM product_questions
		 WHERE sku = $1
		 ORDER BY created_at DESC, id DESC
		 LIMIT 30`,
		sku,
	)
	if err != nil {
		return app.Community{}, fmt.Errorf("postgres community list questions: %w", err)
	}
	defer qRows.Close()

	for qRows.Next() {
		var (
			q          app.Question
			createdAt  time.Time
			answeredAt *time.Time
		)
		if err := qRows.Scan(&q.ID, &q.Question, &q.Answer, &createdAt, &answeredAt); err != nil {
			return app.Community{}, fmt.Errorf("postgres community scan question: %w", err)
		}
		q.AuthorLabel = "Cliente registrado"
		q.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		if answeredAt != nil {
			s := answeredAt.UTC().Format(time.RFC3339)
			q.AnsweredAt = &s
		}
		out.Questions = append(out.Questions, q)
	}
	if err := qRows.Err(); err != nil {
		return app.Community{}, fmt.Errorf("postgres community questions rows: %w", err)
	}

	if viewerOwner != "" {
		if err := s.pool.QueryRow(
			ctx,
			`SELECT EXISTS(SELECT 1 FROM product_reviews WHERE sku = $1 AND owner_id = $2)`,
			sku,
			viewerOwner,
		).Scan(&out.ViewerHasReviewed); err != nil {
			return app.Community{}, fmt.Errorf("postgres community viewer reviewed: %w", err)
		}
		if !out.ViewerHasReviewed {
			if err := s.pool.QueryRow(
				ctx,
				`SELECT EXISTS(
					SELECT 1 FROM web_orders
					WHERE owner_id = $1 AND status = 'CONFIRMED'
					  AND jsonb_typeof(items) = 'array'
					  AND EXISTS (
						SELECT 1 FROM jsonb_array_elements(items) elem WHERE elem->>'sku' = $2
					  )
				)`,
				viewerOwner,
				sku,
			).Scan(&out.ViewerCanReview); err != nil {
				return app.Community{}, fmt.Errorf("postgres community viewer eligibility: %w", err)
			}
		}
	}

	return out, nil
}

func (s *Store) CreateReview(ctx context.Context, owner, sku string, rating int, title, body string) (app.Review, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return app.Review{}, fmt.Errorf("postgres review begin tx: %w", err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = tx.Rollback(cleanup)
	}()

	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", "reviews:"+owner); err != nil {
		return app.Review{}, fmt.Errorf("postgres review lock: %w", err)
	}

	var skuExists bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM catalog_products WHERE sku = $1)", sku).Scan(&skuExists); err != nil {
		return app.Review{}, fmt.Errorf("postgres review check sku: %w", err)
	}
	if !skuExists {
		return app.Review{}, catalog.ErrNotFound
	}

	// Strictly enforce CONFIRMED order ownership for this exact SKU.
	var orderID string
	err = tx.QueryRow(
		ctx,
		`SELECT id::text
		 FROM web_orders
		 WHERE owner_id = $1 AND status = 'CONFIRMED'
		   AND jsonb_typeof(items) = 'array'
		   AND EXISTS (
			SELECT 1 FROM jsonb_array_elements(items) elem WHERE elem->>'sku' = $2
		   )
		 ORDER BY created_at DESC, id DESC
		 LIMIT 1`,
		owner,
		sku,
	).Scan(&orderID)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.Review{}, domain.ErrUnverifiedPurchase
	}
	if err != nil {
		return app.Review{}, fmt.Errorf("postgres review check confirmed order: %w", err)
	}

	var (
		id        int64
		createdAt time.Time
	)
	err = tx.QueryRow(
		ctx,
		`INSERT INTO product_reviews (sku, owner_id, order_id, rating, title, body)
		 VALUES ($1, $2, $3::uuid, $4, $5, $6)
		 RETURNING id, created_at`,
		sku,
		owner,
		orderID,
		rating,
		title,
		body,
	).Scan(&id, &createdAt)
	if isUniqueViolation(err) {
		return app.Review{}, domain.ErrAlreadyReviewed
	}
	if err != nil {
		return app.Review{}, fmt.Errorf("postgres review insert: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return app.Review{}, fmt.Errorf("postgres review commit: %w", err)
	}
	return app.Review{
		ID:               id,
		Rating:           rating,
		Title:            title,
		Body:             body,
		AuthorLabel:      "Comprador verificado",
		VerifiedPurchase: true,
		CreatedAt:        createdAt.UTC().Format(time.RFC3339),
	}, nil
}

func (s *Store) DeleteReview(ctx context.Context, owner, sku string) error {
	tag, err := s.pool.Exec(ctx, "DELETE FROM product_reviews WHERE sku = $1 AND owner_id = $2", sku, owner)
	if err != nil {
		return fmt.Errorf("postgres review delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) CreateQuestion(ctx context.Context, owner, sku, question string) (app.Question, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return app.Question{}, fmt.Errorf("postgres question begin tx: %w", err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = tx.Rollback(cleanup)
	}()

	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", "questions:"+owner); err != nil {
		return app.Question{}, fmt.Errorf("postgres question lock: %w", err)
	}

	var skuExists bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM catalog_products WHERE sku = $1)", sku).Scan(&skuExists); err != nil {
		return app.Question{}, fmt.Errorf("postgres question check sku: %w", err)
	}
	if !skuExists {
		return app.Question{}, catalog.ErrNotFound
	}

	var count int
	if err := tx.QueryRow(
		ctx,
		"SELECT count(*)::integer FROM product_questions WHERE sku = $1 AND owner_id = $2",
		sku,
		owner,
	).Scan(&count); err != nil {
		return app.Question{}, fmt.Errorf("postgres question count: %w", err)
	}
	if count >= domain.MaxQuestionsPerSKUOwner {
		return app.Question{}, domain.ErrLimit
	}

	var (
		id        int64
		createdAt time.Time
	)
	if err := tx.QueryRow(
		ctx,
		`INSERT INTO product_questions (sku, owner_id, question) VALUES ($1, $2, $3) RETURNING id, created_at`,
		sku,
		owner,
		question,
	).Scan(&id, &createdAt); err != nil {
		return app.Question{}, fmt.Errorf("postgres question insert: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return app.Question{}, fmt.Errorf("postgres question commit: %w", err)
	}
	return app.Question{
		ID:          id,
		Question:    question,
		AuthorLabel: "Cliente registrado",
		CreatedAt:   createdAt.UTC().Format(time.RFC3339),
	}, nil
}
