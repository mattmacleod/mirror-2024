package calendar

import (
	"strings"
	"testing"
	"time"
)

var london, _ = time.LoadLocation(timezone)

// icsFile wraps events, given as lines of iCalendar properties, in a calendar.
func icsFile(events ...string) string {
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\nVERSION:2.0\n")
	for _, event := range events {
		b.WriteString("BEGIN:VEVENT\n" + strings.TrimSpace(event) + "\nEND:VEVENT\n")
	}
	b.WriteString("END:VCALENDAR\n")
	return strings.ReplaceAll(b.String(), "\n", "\r\n")
}

// summarise lists events as "title|startDate startTime|endDate endTime".
func summarise(events []Event) string {
	var lines []string
	for _, e := range events {
		line := e.Title + "|" + strings.TrimSpace(e.StartDate+" "+e.StartTime) + "|" + strings.TrimSpace(e.EndDate+" "+e.EndTime)
		if e.MultiDay {
			line += "|multi"
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func TestEvents(t *testing.T) {
	winter := time.Date(2026, 12, 28, 12, 0, 0, 0, london)
	summer := time.Date(2026, 7, 6, 12, 0, 0, 0, london)

	tests := []struct {
		name   string
		now    time.Time
		events []string
		want   string
	}{
		{
			"escaped title and local time", winter,
			[]string{"UID:1\nSUMMARY:Dinner\\, drinks \nDTSTART;TZID=Europe/London:20261230T193000\nDTEND;TZID=Europe/London:20261230T220000"},
			"Dinner, drinks|2026-12-30 19:30|2026-12-30 22:00",
		},
		{
			"UTC, foreign, offset and floating times in summer", summer,
			[]string{
				"UID:1\nSUMMARY:UTC\nDTSTART:20260707T233000Z\nDTEND:20260708T000000Z",
				"UID:2\nSUMMARY:NY\nDTSTART;TZID=America/New_York:20260709T100000\nDTEND;TZID=America/New_York:20260709T110000",
				"UID:3\nSUMMARY:Offset\nDTSTART;TZID=GMT+0100:20260710T100000\nDTEND;TZID=GMT+0100:20260710T110000",
				"UID:4\nSUMMARY:Floating\nDTSTART:20260711T094500\nDTEND:20260711T104500",
			},
			"UTC|2026-07-08 00:30|2026-07-08 01:00\nNY|2026-07-09 15:00|2026-07-09 16:00\nOffset|2026-07-10 10:00|2026-07-10 11:00\nFloating|2026-07-11 09:45|2026-07-11 10:45",
		},
		{
			"all-day events have an exclusive end", winter,
			[]string{
				"UID:1\nSUMMARY:Ended\nDTSTART;VALUE=DATE:20261220\nDTEND;VALUE=DATE:20261228",
				"UID:2\nSUMMARY:Visit\nDTSTART;VALUE=DATE:20261222\nDTEND;VALUE=DATE:20261229",
				"UID:3\nSUMMARY:One day\nDTSTART;VALUE=DATE:20270104\nDTEND;VALUE=DATE:20270105",
				"UID:4\nSUMMARY:Too late\nDTSTART;VALUE=DATE:20270105\nDTEND;VALUE=DATE:20270106",
			},
			"Visit|2026-12-22|2026-12-28|multi\nOne day|2027-01-04|2027-01-04",
		},
		{
			"finished events are hidden, current and overnight ones are not", winter,
			[]string{
				"UID:1\nSUMMARY:Finished\nDTSTART:20261228T090000\nDTEND:20261228T100000",
				"UID:2\nSUMMARY:Current\nDTSTART:20261228T113000\nDTEND:20261228T123000",
				"UID:3\nSUMMARY:Party\nDTSTART:20261231T220000\nDTEND:20270101T070000",
			},
			"Current|2026-12-28 11:30|2026-12-28 12:30\nParty|2026-12-31 22:00|2027-01-01 07:00",
		},
		{
			"cancelled events are hidden", winter,
			[]string{"UID:1\nSUMMARY:Off\nSTATUS:CANCELLED\nDTSTART:20261230T090000\nDTEND:20261230T100000"},
			"",
		},
		{
			"recurring with deleted, moved and cancelled occurrences", winter,
			[]string{
				"UID:1\nSUMMARY:Daily\nDTSTART;TZID=Europe/London:20261201T090000\nDTEND;TZID=Europe/London:20261201T093000\nRRULE:FREQ=DAILY;UNTIL=20270102T235959Z\nEXDATE;TZID=Europe/London:20261229T090000",
				"UID:1\nSUMMARY:Moved\nRECURRENCE-ID;TZID=Europe/London:20261230T090000\nDTSTART;TZID=Europe/London:20261230T150000\nDTEND;TZID=Europe/London:20261230T153000",
				"UID:1\nSUMMARY:Daily\nSTATUS:CANCELLED\nRECURRENCE-ID;TZID=Europe/London:20261231T090000\nDTSTART;TZID=Europe/London:20261231T090000\nDTEND;TZID=Europe/London:20261231T093000",
			},
			"Moved|2026-12-30 15:00|2026-12-30 15:30\nDaily|2027-01-01 09:00|2027-01-01 09:30\nDaily|2027-01-02 09:00|2027-01-02 09:30",
		},
		{
			"recurring keeps its local time across a clock change", time.Date(2026, 10, 23, 12, 0, 0, 0, london),
			[]string{"UID:1\nSUMMARY:Weekly\nDTSTART;TZID=Europe/London:20261001T190000\nDTEND;TZID=Europe/London:20261001T200000\nRRULE:FREQ=WEEKLY"},
			"Weekly|2026-10-29 19:00|2026-10-29 20:00",
		},
		{
			"recurring all-day event that is under way", winter,
			[]string{"UID:1\nSUMMARY:Weekend\nDTSTART;VALUE=DATE:20261213\nDTEND;VALUE=DATE:20261216\nRRULE:FREQ=WEEKLY;INTERVAL=2;UNTIL=20261227"},
			"Weekend|2026-12-27|2026-12-29|multi",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			entries, err := parse(strings.NewReader(icsFile(test.events...)), london, func(err error) { t.Error(err) })
			if err != nil {
				t.Fatal(err)
			}
			if got := summarise(eventsBetween(entries, test.now, daysToShow)); got != test.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, test.want)
			}
		})
	}
}

func TestInvalidEventIsSkipped(t *testing.T) {
	errors := 0
	entries, err := parse(strings.NewReader(icsFile(
		"UID:1\nSUMMARY:Bad\nDTSTART:nonsense",
		"UID:2\nSUMMARY:Good\nDTSTART:20261230T090000\nDTEND:20261230T100000",
	)), london, func(error) { errors++ })
	if err != nil || errors != 1 || len(entries) != 1 {
		t.Errorf("got %d entries, %d errors, %v", len(entries), errors, err)
	}
}

func TestInvalidLinesAreIgnored(t *testing.T) {
	// iCloud really does publish addresses like this one
	entries, err := parse(strings.NewReader(icsFile(
		"UID:1\nLOCATION:1 High Street\nHIGH STREET:Hornsey\nN8 7FG:United Kingdom:\n\nno colon\nSUMMARY:Good\nDTSTART:20261230T090000\nDTEND:20261230T100000\nBEGIN:VALARM\nSUMMARY:Alarm\nEND:VALARM",
	)), london, func(err error) { t.Error(err) })
	if err != nil || len(entries) != 1 || entries[0].title != "Good" {
		t.Errorf("got %+v, %v", entries, err)
	}
}

func TestIncompleteFileIsRejected(t *testing.T) {
	for _, s := range []string{"", "<html></html>", "BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\n"} {
		if _, err := parse(strings.NewReader(s), london, func(error) {}); err == nil {
			t.Errorf("expected an error for %q", s)
		}
	}
}
