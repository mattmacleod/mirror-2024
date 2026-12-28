package calendar

import (
	"errors"
	"io"
	"strings"
)

// property is one line of an iCalendar file, such as
// "DTSTART;TZID=Europe/London:20261230T193000".
type property struct {
	name  string
	tzid  string
	value string
}

// vevent is the properties of one event.
type vevent []property

// get returns the first property with a name, or nil.
func (e vevent) get(name string) *property {
	for i := range e {
		if e[i].name == name {
			return &e[i]
		}
	}
	return nil
}

func (e vevent) value(name string) string {
	if p := e.get(name); p != nil {
		return p.value
	}
	return ""
}

// readEvents extracts the events from an iCalendar file.
//
// This is deliberately lenient. iCloud can publish files with invalid lines,
// such as addresses with unescaped line breaks, which stricter libraries reject.
func readEvents(r io.Reader) ([]vevent, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	// Long lines are folded by adding a line break and a space.
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	text = strings.NewReplacer("\n ", "", "\n\t", "").Replace(text)
	if !strings.HasPrefix(text, "BEGIN:VCALENDAR") || !strings.Contains(text, "\nEND:VCALENDAR") {
		return nil, errors.New("not a complete iCalendar file")
	}

	var events []vevent
	var current vevent
	var components []string // The components that contain the current line
	for _, line := range strings.Split(text, "\n") {
		p, ok := parseProperty(line)
		if !ok {
			continue
		}
		switch p.name {
		case "BEGIN":
			components = append(components, p.value)
			if p.value == "VEVENT" {
				current = nil
			}
		case "END":
			if p.value == "VEVENT" {
				events = append(events, current)
			}
			if len(components) > 0 {
				components = components[:len(components)-1]
			}
		default:
			// Ignore anything nested in an event, such as an alarm
			if len(components) > 0 && components[len(components)-1] == "VEVENT" {
				current = append(current, p)
			}
		}
	}
	return events, nil
}

func parseProperty(line string) (property, bool) {
	// The value starts at the first colon that isn't in a quoted parameter.
	quoted := false
	colon := strings.IndexFunc(line, func(r rune) bool {
		if r == '"' {
			quoted = !quoted
		}
		return r == ':' && !quoted
	})
	if colon < 0 {
		return property{}, false
	}

	name, params, _ := strings.Cut(line[:colon], ";")
	p := property{name: strings.ToUpper(name), value: line[colon+1:]}
	for _, param := range strings.Split(params, ";") {
		if key, value, _ := strings.Cut(param, "="); strings.EqualFold(key, "TZID") {
			p.tzid = strings.Trim(value, `"`)
		}
	}
	return p, true
}

var unescapeText = strings.NewReplacer(`\\`, `\`, `\n`, " ", `\N`, " ", `\;`, ";", `\,`, ",").Replace
