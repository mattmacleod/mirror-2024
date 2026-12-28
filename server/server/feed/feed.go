// Package feed fetches and caches data from other websites.
package feed

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sync"
	"time"
)

const (
	retryInterval = time.Minute
	fetchTimeout  = 20 * time.Second
)

// Feed is a cached copy of a remote file. It is refreshed when it is read, if
// it is old enough.
type Feed[T any] struct {
	name     string // For logging, because URLs can be secret
	url      string
	interval time.Duration
	parse    func(io.Reader) (T, error)
	client   *http.Client

	mu        sync.Mutex
	data      T
	loaded    bool
	nextFetch time.Time
}

// New returns a feed that is fetched at most once per interval.
func New[T any](name, url string, interval time.Duration, parse func(io.Reader) (T, error)) *Feed[T] {
	return &Feed[T]{
		name:     name,
		url:      url,
		interval: interval,
		parse:    parse,
		client:   &http.Client{Timeout: fetchTimeout},
	}
}

// Get returns the parsed data. If it can't be refreshed, the last good copy is
// returned. There is only an error if it has never loaded.
func (f *Feed[T]) Get(now time.Time) (T, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if !now.Before(f.nextFetch) {
		if data, err := f.fetch(); err != nil {
			slog.Error("failed to refresh feed", "feed", f.name, "error", err)
			f.nextFetch = now.Add(retryInterval)
		} else {
			f.data = data
			f.loaded = true
			f.nextFetch = now.Add(f.interval)
		}
	}

	if !f.loaded {
		return f.data, fmt.Errorf("%s is not available", f.name)
	}
	return f.data, nil
}

func (f *Feed[T]) fetch() (T, error) {
	var none T

	response, err := f.client.Get(f.url)
	if err != nil {
		// The error includes the URL, which must not be logged.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return none, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return none, fmt.Errorf("unexpected status %d", response.StatusCode)
	}
	return f.parse(response.Body)
}
