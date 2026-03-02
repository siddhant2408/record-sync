package repository

import (
	"context"
	"errors"
	"testing"
)

type mockFetcher struct {
	limit int
	err   error
}

func (m *mockFetcher) FetchLimit(_ context.Context, _ string) (int, error) {
	if m.err != nil {
		return 0, m.err
	}
	return m.limit, nil
}

func TestLimitRepositoryGetLimit(t *testing.T) {
	repo := NewLimitRepository(&mockFetcher{limit: 25})

	limit, err := repo.GetLimit(context.Background(), "salesforce")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if limit != 25 {
		t.Fatalf("expected limit 25, got %d", limit)
	}
}

func TestLimitRepositoryGetLimitFetcherError(t *testing.T) {
	expectedErr := errors.New("fetch failed")
	repo := NewLimitRepository(&mockFetcher{err: expectedErr})

	_, err := repo.GetLimit(context.Background(), "salesforce")
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected error %v, got %v", expectedErr, err)
	}
}

func TestLimitRepositoryGetLimitInvalidLimit(t *testing.T) {
	repo := NewLimitRepository(&mockFetcher{limit: 0})

	_, err := repo.GetLimit(context.Background(), "salesforce")
	if !errors.Is(err, ErrInvalidLimit) {
		t.Fatalf("expected ErrInvalidLimit, got %v", err)
	}
}
