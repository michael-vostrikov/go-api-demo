package userapi

import (
	"context"
	"log/slog"
	"time"

	"go-demo/internal/domain"
)

const (
	reviewBatchSize   = 100
	reviewSendTimeout = 10 * time.Second
)

type reviewQueue interface {
	ListIDsByStatus(ctx context.Context, status domain.ReviewStatus, limit int) ([]int, error)
	GetForUpdate(ctx context.Context, id int) (domain.Review, error)
	UpdateStatus(ctx context.Context, review domain.Review) error
}

type ReviewClient interface {
	Send(ctx context.Context, review domain.Review) error
}

type StubReviewClient struct{}

func (StubReviewClient) Send(ctx context.Context, review domain.Review) error {
	slog.InfoContext(ctx, "review sent", "review_id", review.ID, "product_id", review.ProductID)
	return nil
}

type ReviewSender struct {
	tx       transactor
	reviews  reviewQueue
	client   ReviewClient
	interval time.Duration
}

func NewReviewSender(tx transactor, reviews reviewQueue, client ReviewClient, interval time.Duration) *ReviewSender {
	return &ReviewSender{tx: tx, reviews: reviews, client: client, interval: interval}
}

func (s *ReviewSender) Run(ctx context.Context) {
	timer := time.NewTimer(s.interval)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			s.sendAll(ctx)
			timer.Reset(s.interval)
		}
	}
}

func (s *ReviewSender) sendAll(ctx context.Context) {
	ids, err := s.reviews.ListIDsByStatus(ctx, domain.ReviewStatusCreated, reviewBatchSize)
	if err != nil {
		if ctx.Err() == nil {
			slog.ErrorContext(ctx, "failed to load reviews", "error", err)
		}
		return
	}

	for _, id := range ids {
		if err := s.send(ctx, id); err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.WarnContext(ctx, "failed to send review", "review_id", id, "error", err)
		}
	}
}

func (s *ReviewSender) send(ctx context.Context, id int) error {
	return s.tx.InTx(ctx, func(ctx context.Context) error {
		review, err := s.reviews.GetForUpdate(ctx, id)
		if err != nil {
			return err
		}

		if review.Status != domain.ReviewStatusCreated {
			return nil
		}

		sendCtx, cancel := context.WithTimeout(ctx, reviewSendTimeout)
		defer cancel()

		if err := s.client.Send(sendCtx, review); err != nil {
			return err
		}

		review.Status = domain.ReviewStatusSent
		return s.reviews.UpdateStatus(ctx, review)
	})
}
