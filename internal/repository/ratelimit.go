package repository

import (
	"context"
	"errors"
	"fmt"
)

var ErrInvalidLimit = errors.New("invalid rate limit")

// LimitFetcher reads raw per-provider limits from a backing source.
type LimitFetcher interface {
	FetchLimit(ctx context.Context, provider string) (int, error)
}

// LimitRepository provides validated rate-limit values for providers.
type LimitRepository struct {
	fetcher LimitFetcher
}

// NewLimitRepository constructs a limit repository.
func NewLimitRepository(fetcher LimitFetcher) *LimitRepository {
	return &LimitRepository{fetcher: fetcher}
}

// GetLimit returns a positive limit value for the given provider.
func (r *LimitRepository) GetLimit(ctx context.Context, provider string) (int, error) {
	limit, err := r.fetcher.FetchLimit(ctx, provider)
	if err != nil {
		return 0, err
	}
	if limit <= 0 {
		return 0, fmt.Errorf("%w: provider=%s limit=%d", ErrInvalidLimit, provider, limit)
	}
	return limit, nil
}
