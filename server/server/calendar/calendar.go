// Package calendar reads a published iCalendar feed, such as a shared iCloud
// calendar, and lists its upcoming events.
//
// The server does this rather than the browser because iCloud doesn't send CORS
// headers, and because the feed's URL is a secret.
package calendar

import (
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/mattmacleod/mirror-2024/server/feed"
)

const (
	timezone        = "Europe/London"
	daysToShow      = 8 // Today and the following week
	refreshInterval = 10 * time.Minute
)

// Upcoming is the calendar data needed by the UI.
type Upcoming struct {
	Today  string  `json:"today"`
	Events []Event `json:"events"`
}

// Calendar is a remote calendar.
type Calendar struct {
	feed *feed.Feed[[]entry]
	loc  *time.Location
}

// New returns a calendar for the feed at the given URL, which can use the
// webcal scheme.
func New(url string) (*Calendar, error) {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return nil, err
	}

	if rest, ok := strings.CutPrefix(url, "webcal://"); ok {
		url = "https://" + rest
	}

	return &Calendar{
		feed: feed.New("calendar", url, refreshInterval, func(r io.Reader) ([]entry, error) {
			return parse(r, loc, func(err error) {
				slog.Warn("skipped calendar event", "error", err)
			})
		}),
		loc: loc,
	}, nil
}

// Upcoming returns the events for today and the following week.
func (c *Calendar) Upcoming(now time.Time) (*Upcoming, error) {
	entries, err := c.feed.Get(now)
	if err != nil {
		return nil, err
	}

	now = now.In(c.loc)
	return &Upcoming{
		Today:  now.Format(dateFormat),
		Events: eventsBetween(entries, now, daysToShow),
	}, nil
}
