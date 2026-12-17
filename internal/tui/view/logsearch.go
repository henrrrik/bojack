package view

import (
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/henrrrik/bojack/internal/runway"
)

// logSearch is the text search on the logs tab. It narrows the lines
// already fetched, so it only finds what the range and limit let through;
// it is not sent to the CLI.
type logSearch struct {
	text   string
	typing bool
}

// claimsKey reports whether the search wants k before the global bindings:
// every key while it is typed, and esc (to clear it) while it is applied.
func (s logSearch) claimsKey(k string) bool {
	return s.typing || (s.text != "" && k == "esc")
}

// key handles a key press on the logs tab. ok is false if the key is not
// for the search; while the search is typed, every key is.
func (s logSearch) key(k tea.KeyPressMsg) (next logSearch, ok bool) {
	if !s.typing {
		return s.keyWhenIdle(k)
	}
	switch k.Code {
	case tea.KeyEnter:
		s.typing = false
	case tea.KeyEscape:
		return logSearch{}, true
	case tea.KeyBackspace:
		if r := []rune(s.text); len(r) > 0 {
			s.text = string(r[:len(r)-1])
		}
	default:
		s.text += k.Text
	}
	return s, true
}

// keyWhenIdle opens the search, or clears an applied one.
func (s logSearch) keyWhenIdle(k tea.KeyPressMsg) (logSearch, bool) {
	switch {
	case k.String() == filterKey:
		s.typing = true
		return s, true
	case k.Code == tea.KeyEscape && s.text != "":
		return logSearch{}, true
	}
	return s, false
}

// paste adds pasted text to a search being typed.
func (s logSearch) paste(p tea.PasteMsg) logSearch {
	if s.typing {
		s.text += p.Content
	}
	return s
}

// filter returns the entries that match the search: case-insensitively, in
// the time, type or content. With no search it returns them all.
func (s logSearch) filter(logs []runway.LogEntry) []runway.LogEntry {
	if s.text == "" {
		return logs
	}
	q := strings.ToLower(s.text)
	var out []runway.LogEntry
	for _, e := range logs {
		if rowMatches([]string{e.Time, e.Type, e.Content}, q) {
			out = append(out, e)
		}
	}
	return out
}

// status renders the search line with how many of the fetched lines match,
// or "" if there is no search.
func (s logSearch) status(styles DetailStyles, shown, total int) string {
	if !s.typing && s.text == "" {
		return ""
	}
	text := "Search: " + s.text
	if s.typing {
		text += "█"
	}
	return styles.Value.Render(text + "   " + strconv.Itoa(shown) + " of " + strconv.Itoa(total) + " lines")
}
