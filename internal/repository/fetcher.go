package repository

import "context"

// StaticLimitFetcher returns in-memory provider limits for local usage/tests.
type StaticLimitFetcher struct {
	limits       map[string]int
	defaultLimit int
}

// NewStaticLimitFetcher builds a static fetcher with provider overrides and default.
func NewStaticLimitFetcher(limits map[string]int, defaultLimit int) *StaticLimitFetcher {
	return &StaticLimitFetcher{limits: limits, defaultLimit: defaultLimit}
}

// FetchLimit returns provider-specific limit if configured, else default.
func (f *StaticLimitFetcher) FetchLimit(_ context.Context, provider string) (int, error) {
	if limit, ok := f.limits[provider]; ok {
		return limit, nil
	}
	return f.defaultLimit, nil
}
