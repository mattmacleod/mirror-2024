package calendar

import (
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	// Embed the timezone database, because the runtime image may not have one.
	_ "time/tzdata"

	"github.com/teambition/rrule-go"
)

const dateFormat = "2006-01-02"

// Event is a single occurrence of a calendar event, with dates and times
// already converted to the mirror's timezone.
type Event struct {
	Title string `json:"title"`

	// StartDate and EndDate are both inclusive.
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`

	// StartTime and EndTime are empty for all-day events.
	StartTime string `json:"startTime,omitempty"`
	EndTime   string `json:"endTime,omitempty"`

	AllDay bool `json:"allDay"`

	// MultiDay is true for events that are best shown as spanning several days.
	// It excludes events that merely run past midnight.
	MultiDay bool `json:"multiDay"`
}

// entry is an event as defined in the calendar file, before expanding any
// recurrence. All-day entries use midnight UTC, so that adding days is not
// affected by daylight saving.
type entry struct {
	title    string
	start    time.Time
	duration time.Duration
	allDay   bool
	rule     *rrule.RRule

	// Unix times of occurrences of the rule which are deleted or replaced.
	skip map[int64]bool
}

// parse reads an iCalendar file. Events that can't be understood are passed to
// onError and skipped, so that one odd entry doesn't hide the whole calendar.
func parse(r io.Reader, loc *time.Location, onError func(error)) ([]entry, error) {
	events, err := readEvents(r)
	if err != nil {
		return nil, err
	}

	var entries []entry
	masters := map[string]int{}          // UID to index in entries
	replaced := map[string][]time.Time{} // UID to replaced occurrences

	for _, event := range events {
		uid := event.value("UID")

		// A changed occurrence of a recurring event is a separate event with the
		// same UID. Note which occurrence it replaces, even if it is cancelled.
		recurrenceID := event.get("RECURRENCE-ID")
		if recurrenceID != nil {
			times, _, err := parseTimes(recurrenceID, loc)
			if err != nil {
				onError(err)
				continue
			}
			replaced[uid] = append(replaced[uid], times...)
		}

		if event.value("STATUS") == "CANCELLED" {
			continue
		}

		e, err := parseEvent(event, loc)
		if err != nil {
			onError(err)
			continue
		}
		if recurrenceID == nil {
			masters[uid] = len(entries)
		}
		entries = append(entries, e)
	}

	for uid, times := range replaced {
		if i, ok := masters[uid]; ok {
			for _, t := range times {
				entries[i].skip[t.Unix()] = true
			}
		}
	}

	return entries, nil
}

func parseEvent(event vevent, loc *time.Location) (entry, error) {
	e := entry{
		title: strings.TrimSpace(unescapeText(event.value("SUMMARY"))),
		skip:  map[int64]bool{},
	}

	startProp := event.get("DTSTART")
	if startProp == nil {
		return e, fmt.Errorf("event has no start")
	}
	starts, allDay, err := parseTimes(startProp, loc)
	if err != nil {
		return e, err
	}
	e.start, e.allDay = starts[0], allDay

	if endProp := event.get("DTEND"); endProp != nil {
		ends, _, err := parseTimes(endProp, loc)
		if err != nil {
			return e, err
		}
		e.duration = max(ends[0].Sub(e.start), 0)
	}
	if e.allDay {
		e.duration = max(e.duration, 24*time.Hour)
	}

	if rule := event.value("RRULE"); rule != "" {
		option, err := rrule.StrToROption(rule)
		if err != nil {
			return e, fmt.Errorf("invalid recurrence rule: %w", err)
		}
		option.Dtstart = e.start
		if e.rule, err = rrule.NewRRule(*option); err != nil {
			return e, fmt.Errorf("invalid recurrence rule: %w", err)
		}
	}

	for _, prop := range event {
		if prop.name != "EXDATE" {
			continue
		}
		times, _, err := parseTimes(&prop, loc)
		if err != nil {
			return e, err
		}
		for _, t := range times {
			e.skip[t.Unix()] = true
		}
	}

	return e, nil
}

// eventsBetween returns the occurrences that overlap a number of days starting
// with the one containing now. Events that have already finished are left out.
func eventsBetween(entries []entry, now time.Time, days int) []Event {
	firstDate := now.Format(dateFormat)
	lastDate := now.AddDate(0, 0, days-1).Format(dateFormat)

	events := []Event{}
	add := func(e entry, start time.Time) {
		end := start.Add(e.duration)
		if !e.allDay {
			start, end = start.In(now.Location()), end.In(now.Location())
			if end.Before(now) {
				return
			}
		}

		// The end is exclusive, so an event ending at midnight belongs to the
		// day before.
		last := end
		if e.duration > 0 {
			last = end.Add(-time.Second)
		}

		event := Event{
			Title:     e.title,
			StartDate: start.Format(dateFormat),
			EndDate:   last.Format(dateFormat),
			AllDay:    e.allDay,
			MultiDay:  e.duration > 24*time.Hour,
		}
		if !e.allDay {
			event.StartTime = start.Format("15:04")
			event.EndTime = end.Format("15:04")
		}
		if event.EndDate >= firstDate && event.StartDate <= lastDate {
			events = append(events, event)
		}
	}

	for _, e := range entries {
		if e.rule == nil {
			add(e, e.start)
			continue
		}

		// Search a day too far each way to allow for timezones. The exact check
		// is made when adding.
		from := now.Add(-e.duration).AddDate(0, 0, -2)
		to := now.AddDate(0, 0, days+1)
		for _, start := range e.rule.Between(from, to, true) {
			if !e.skip[start.Unix()] {
				add(e, start)
			}
		}
	}

	sort.SliceStable(events, func(i, j int) bool {
		a, b := events[i], events[j]
		if a.StartDate != b.StartDate {
			return a.StartDate < b.StartDate
		}
		if a.StartTime != b.StartTime {
			return a.StartTime < b.StartTime // All-day events come first
		}
		return a.Title < b.Title
	})

	return events
}

// parseTimes reads a property containing one or more dates or times. The second
// return value is true if they are dates.
func parseTimes(prop *property, loc *time.Location) ([]time.Time, bool, error) {
	if prop.tzid != "" {
		loc = findLocation(prop.tzid, loc)
	}

	var times []time.Time
	allDay := false
	for _, s := range strings.Split(prop.value, ",") {
		var t time.Time
		var err error
		switch {
		case len(s) == len("20060102"):
			allDay = true
			t, err = time.Parse("20060102", s)
		case strings.HasSuffix(s, "Z"):
			t, err = time.Parse("20060102T150405Z", s)
		default:
			t, err = time.ParseInLocation("20060102T150405", s, loc)
		}
		if err != nil {
			return nil, false, err
		}
		times = append(times, t)
	}
	return times, allDay, nil
}

var offsetPattern = regexp.MustCompile(`^GMT([+-])(\d{2})(\d{2})$`)

// findLocation looks up a timezone. As well as the standard names, iCloud uses
// ones like "GMT+0100", where + means ahead of GMT.
func findLocation(name string, fallback *time.Location) *time.Location {
	if m := offsetPattern.FindStringSubmatch(name); m != nil {
		hours, _ := strconv.Atoi(m[2])
		minutes, _ := strconv.Atoi(m[3])
		offset := hours*3600 + minutes*60
		if m[1] == "-" {
			offset = -offset
		}
		return time.FixedZone(name, offset)
	}
	if loc, err := time.LoadLocation(name); err == nil {
		return loc
	}
	return fallback
}
