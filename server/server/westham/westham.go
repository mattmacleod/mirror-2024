// Package westham finds West Ham's next home match, because the crowds make
// Stratford station very busy.
//
// The server does this rather than the browser because ESPN doesn't reliably
// send CORS headers.
package westham

import (
	"encoding/json"
	"io"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mattmacleod/mirror-2024/server/feed"
)

const (
	teamID = "371"

	// An undocumented API. "all" covers every competition, so this includes cup
	// matches and keeps working if West Ham change division.
	fixturesURL = "https://site.api.espn.com/apis/site/v2/sports/soccer/all/teams/" + teamID + "/schedule?fixture=true"

	refreshInterval = 30 * time.Minute

	// Estimates of when Stratford is busy, relative to kick-off.
	arrivingFrom = -2 * time.Hour
	leavingFrom  = 105 * time.Minute
	leavingUntil = 3 * time.Hour
)

// Match is a home match.
type Match struct {
	Opponent      string    `json:"opponent"`
	KickOff       time.Time `json:"kickOff"`
	TimeConfirmed bool      `json:"timeConfirmed"`

	ArrivingFrom time.Time `json:"arrivingFrom"`
	LeavingFrom  time.Time `json:"leavingFrom"`
	LeavingUntil time.Time `json:"leavingUntil"`
}

// Fixtures is West Ham's upcoming home matches.
type Fixtures struct {
	feed *feed.Feed[[]Match]

	mu   sync.Mutex
	next *Match
}

// New returns West Ham's fixtures.
func New() *Fixtures {
	return newFromURL(fixturesURL)
}

func newFromURL(url string) *Fixtures {
	return &Fixtures{feed: feed.New("West Ham fixtures", url, refreshInterval, parse)}
}

// Next returns the next home match, or nil if there isn't one. This includes a
// match that has started, until the crowds have gone.
func (f *Fixtures) Next(now time.Time) (*Match, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	// The API drops matches once they are played, so remember one that has
	// started instead of looking it up again.
	if f.next != nil && !now.Before(f.next.KickOff) && now.Before(f.next.LeavingUntil) {
		return f.next, nil
	}

	matches, err := f.feed.Get(now)
	if err != nil {
		return nil, err
	}

	f.next = nil
	for i := range matches {
		if now.Before(matches[i].LeavingUntil) {
			f.next = &matches[i]
			break
		}
	}
	return f.next, nil
}

type schedule struct {
	Events []struct {
		Date         string `json:"date"`
		Competitions []struct {
			NeutralSite bool  `json:"neutralSite"`
			TimeValid   *bool `json:"timeValid"`
			Status      struct {
				Type struct {
					Name string `json:"name"`
				} `json:"type"`
			} `json:"status"`
			Competitors []struct {
				HomeAway string `json:"homeAway"`
				Team     struct {
					ID          string `json:"id"`
					DisplayName string `json:"displayName"`
				} `json:"team"`
			} `json:"competitors"`
		} `json:"competitions"`
	} `json:"events"`
}

// parse returns the home matches, in date order.
func parse(r io.Reader) ([]Match, error) {
	var s schedule
	if err := json.NewDecoder(r).Decode(&s); err != nil {
		return nil, err
	}

	matches := []Match{}
	for _, event := range s.Events {
		if len(event.Competitions) == 0 {
			continue
		}
		competition := event.Competitions[0]

		home, opponent := false, ""
		for _, c := range competition.Competitors {
			if c.Team.ID != teamID {
				opponent = c.Team.DisplayName
			} else if c.HomeAway == "home" {
				home = true
			}
		}

		status := competition.Status.Type.Name
		off := strings.Contains(status, "POSTPONED") || strings.Contains(status, "CANCEL") || strings.Contains(status, "ABANDONED")
		if !home || competition.NeutralSite || off {
			continue
		}

		// Dates usually have no seconds, which isn't valid in RFC 3339
		kickOff, err := time.Parse("2006-01-02T15:04Z07:00", event.Date)
		if err != nil {
			if kickOff, err = time.Parse(time.RFC3339, event.Date); err != nil {
				return nil, err
			}
		}

		matches = append(matches, Match{
			Opponent:      opponent,
			KickOff:       kickOff,
			TimeConfirmed: competition.TimeValid == nil || *competition.TimeValid,
			ArrivingFrom:  kickOff.Add(arrivingFrom),
			LeavingFrom:   kickOff.Add(leavingFrom),
			LeavingUntil:  kickOff.Add(leavingUntil),
		})
	}

	sort.Slice(matches, func(i, j int) bool { return matches[i].KickOff.Before(matches[j].KickOff) })
	return matches, nil
}
