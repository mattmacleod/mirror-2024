package westham

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func event(date, home, away, status string, neutral bool) string {
	return fmt.Sprintf(`{"date":%q,"competitions":[{"neutralSite":%t,"timeValid":true,"status":{"type":{"name":%q}},"competitors":[
		{"homeAway":"home","team":{"id":%q,"displayName":"Team %s"}},{"homeAway":"away","team":{"id":%q,"displayName":"Team %s"}}]}]}`,
		date, neutral, status, home, home, away, away)
}

func body(events ...string) string {
	return `{"events":[` + strings.Join(events, ",") + `]}`
}

func TestOnlyHomeMatchesAreIncluded(t *testing.T) {
	matches, err := parse(strings.NewReader(body(
		event("2027-01-27T19:45Z", teamID, "5", "STATUS_SCHEDULED", false),
		event("2027-01-01T15:00Z", "1", teamID, "STATUS_SCHEDULED", false),
		event("2027-01-02T15:00Z", teamID, "2", "STATUS_POSTPONED", false),
		event("2027-01-03T15:00Z", teamID, "3", "STATUS_SCHEDULED", true),
		event("2027-01-15T20:00Z", teamID, "4", "STATUS_SCHEDULED", false),
	)))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 2 || matches[0].Opponent != "Team 4" || matches[1].Opponent != "Team 5" {
		t.Errorf("unexpected matches: %+v", matches)
	}
}

func TestMatchIsRememberedOnceStarted(t *testing.T) {
	response := body(event("2027-01-15T20:00Z", teamID, "4", "STATUS_SCHEDULED", false))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(response))
	}))
	defer server.Close()

	f := newFromURL(server.URL)
	kickOff := time.Date(2027, 1, 15, 20, 0, 0, 0, time.UTC)

	check := func(after time.Duration, want bool) {
		t.Helper()
		match, err := f.Next(kickOff.Add(after))
		if err != nil || (match != nil) != want {
			t.Errorf("%v after kick-off: got %v, %v", after, match, err)
		}
	}

	check(-time.Minute, true)
	response = body()
	check(time.Hour, true)
	check(leavingUntil-time.Minute, true)
	check(leavingUntil, false)
}

func TestPostponedMatchIsForgotten(t *testing.T) {
	response := body(event("2027-01-15T20:00Z", teamID, "4", "STATUS_SCHEDULED", false))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(response))
	}))
	defer server.Close()

	f := newFromURL(server.URL)
	now := time.Date(2027, 1, 15, 12, 0, 0, 0, time.UTC)
	if match, err := f.Next(now); match == nil || err != nil {
		t.Fatalf("got %v, %v", match, err)
	}

	response = body()
	if match, err := f.Next(now.Add(refreshInterval)); match != nil || err != nil {
		t.Errorf("got %v, %v", match, err)
	}
}
