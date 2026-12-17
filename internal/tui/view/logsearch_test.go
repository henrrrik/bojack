package view

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/henrrrik/bojack/internal/msg"
	"github.com/henrrrik/bojack/internal/runway"
)

var searchLogs = []runway.LogEntry{
	{Content: "listening on :8080", Time: "2026-11-07T10:00:00Z", Type: "app"},
	{Content: "Error: connection refused", Time: "2026-11-07T10:01:00Z", Type: "app"},
	{Content: "step 3 of 9", Time: "2026-11-07T09:00:00Z", Type: "build"},
}

func withLogs(m AppDetailModel, logs []runway.LogEntry) AppDetailModel {
	m, _ = m.Update(msg.AppLogsResultMsg{Resource: msg.Resource{Name: "my-app"}, Logs: logs, Options: m.LogOptions()})
	return m
}

func searchModel() AppDetailModel {
	m := NewAppDetailModel("my-app", testDetailStyles(), 120, 24)
	m.activeTab = appLogsTab
	return withLogs(m, searchLogs)
}

// typeInto sends keys to m: "enter", "esc", "backspace" and "tab" by name,
// anything else as typed text. It fails if a key returns a command.
func typeInto(t *testing.T, m AppDetailModel, keys ...string) AppDetailModel {
	t.Helper()
	named := map[string]rune{"enter": tea.KeyEnter, "esc": tea.KeyEsc, "backspace": tea.KeyBackspace, "tab": tea.KeyTab}
	for _, k := range keys {
		press := key(k)
		if code, ok := named[k]; ok {
			press = tea.KeyPressMsg{Code: code}
		}
		var cmd tea.Cmd
		if m, cmd = m.Update(press); cmd != nil {
			t.Fatalf("key %q returned a command: %#v", k, cmd())
		}
	}
	return m
}

func TestLogSearchNarrowsLines(t *testing.T) {
	out := ansi.Strip(typeInto(t, searchModel(), "/", "e", "r", "r").View())
	if !strings.Contains(out, "connection refused") || strings.Contains(out, "listening") || strings.Contains(out, "step 3") {
		t.Errorf("search 'err' should show only the matching line, case-insensitively:\n%s", out)
	}
	if !strings.Contains(out, "Search: err") || !strings.Contains(out, "1 of 3 lines") {
		t.Errorf("should show the search and how many lines match:\n%s", out)
	}
	if !strings.Contains(out, "enter: apply") || strings.Contains(out, "t: range") {
		t.Errorf("help should be for typing a search:\n%s", out)
	}
}

func TestLogSearchMatchesTypeAndTime(t *testing.T) {
	if out := ansi.Strip(typeInto(t, searchModel(), "/", "B", "U", "I", "L", "D").View()); !strings.Contains(out, "step 3") || strings.Contains(out, "listening") {
		t.Errorf("search should match the log type:\n%s", out)
	}
	if out := ansi.Strip(typeInto(t, searchModel(), "/", "T", "0", "9").View()); !strings.Contains(out, "step 3") || strings.Contains(out, "listening") {
		t.Errorf("search should match the timestamp:\n%s", out)
	}
}

func TestLogSearchTypingTakesEveryKey(t *testing.T) {
	// Each of these does something else on the logs tab or globally.
	m := typeInto(t, searchModel(), "/", "a", "b", "s", "t", "l", "f", "R", "q", "r", "o", " ", "/", "tab")
	out := ansi.Strip(m.View())
	if !strings.Contains(out, "Search: abstlfRqro /") {
		t.Errorf("every key should be typed into the search:\n%s", out)
	}
	if m.LogOptions() != DefaultLogOptions || m.activeTab != appLogsTab || m.follow.on || m.actions.claimsKeys() {
		t.Errorf("typing should not change options (%+v), tab (%d), follow (%v) or start an action", m.LogOptions(), m.activeTab, m.follow.on)
	}
	for _, k := range []string{"q", "r", "o", "esc", "backspace"} {
		if !m.ClaimsKey(k) {
			t.Errorf("the view should claim %q while a search is typed", k)
		}
	}
}

func TestLogSearchApplyThenClear(t *testing.T) {
	m := typeInto(t, searchModel(), "/", "e", "r", "x", "backspace", "enter")
	out := ansi.Strip(m.View())
	if !strings.Contains(out, "Search: er") || !strings.Contains(out, "esc: clear search") || !strings.Contains(out, "t: range") {
		t.Errorf("an applied search should stay visible, with the usual keys back:\n%s", out)
	}
	if m.ClaimsKey("q") || !m.ClaimsKey("esc") {
		t.Error("an applied search should claim only esc")
	}
	if toggled, cmd := m.Update(key("s")); cmd == nil || !toggled.LogOptions().NoSystem {
		t.Error("the logs keys should work again once the search is applied")
	}
}

func TestLogSearchEscClearsAppliedSearch(t *testing.T) {
	m := typeInto(t, searchModel(), "/", "e", "r", "enter", "esc")
	if out := ansi.Strip(m.View()); strings.Contains(out, "Search:") || !strings.Contains(out, "listening") || m.ClaimsKey("esc") {
		t.Errorf("esc should clear the search and show every line:\n%s", out)
	}
}

func TestLogSearchEscWhileTypingClears(t *testing.T) {
	m := typeInto(t, searchModel(), "/", "e", "r", "esc")
	if out := ansi.Strip(m.View()); strings.Contains(out, "Search:") || !strings.Contains(out, "listening") || m.ClaimsKey("q") {
		t.Errorf("esc while typing should clear the search:\n%s", out)
	}
	if m = typeInto(t, searchModel(), "/", "enter"); m.ClaimsKey("esc") || strings.Contains(ansi.Strip(m.View()), "Search:") {
		t.Error("applying an empty search should leave no search")
	}
}

func TestLogSearchPaste(t *testing.T) {
	m := typeInto(t, searchModel(), "/")
	m, _ = m.Update(tea.PasteMsg{Content: "refused"})
	if out := ansi.Strip(m.View()); !strings.Contains(out, "Search: refused") || strings.Contains(out, "listening") {
		t.Errorf("pasted text should go into the search:\n%s", out)
	}
	m, _ = searchModel().Update(tea.PasteMsg{Content: "refused"})
	if out := ansi.Strip(m.View()); strings.Contains(out, "Search:") {
		t.Errorf("a paste with no search open should do nothing:\n%s", out)
	}
}

func TestLogSearchSurvivesRefetch(t *testing.T) {
	m := typeInto(t, searchModel(), "/", "e", "r", "r", "enter")
	m = withLogs(m, []runway.LogEntry{{Content: "all good"}, {Content: "new error"}, {Content: "another ERROR"}, {Content: "fine"}})
	out := ansi.Strip(m.View())
	if !strings.Contains(out, "new error") || !strings.Contains(out, "another ERROR") || strings.Contains(out, "all good") || !strings.Contains(out, "2 of 4 lines") {
		t.Errorf("the search should apply to lines fetched later:\n%s", out)
	}
}

func TestLogSearchNoMatch(t *testing.T) {
	out := ansi.Strip(typeInto(t, searchModel(), "/", "z", "z").View())
	if !strings.Contains(out, `No log lines match "zz".`) || !strings.Contains(out, "0 of 3 lines") {
		t.Errorf("should say that nothing matches:\n%s", out)
	}
}

func TestLogSearchOnlyOnLogsTab(t *testing.T) {
	m := NewAppDetailModel("my-app", testDetailStyles(), 120, 24)
	m = withLogs(m, searchLogs)
	m = typeInto(t, m, "/", "e")
	if m.ClaimsKey("q") {
		t.Error("/ outside the logs tab should not open a search")
	}
	m.activeTab = appLogsTab
	if out := ansi.Strip(m.View()); strings.Contains(out, "Search:") || !strings.Contains(out, "/: search") {
		t.Errorf("the logs tab should offer the search, with none open:\n%s", out)
	}
}

func TestLogSearchLeavesActionPromptAlone(t *testing.T) {
	m, _ := searchModel().Update(key("R")) // asks to confirm a restart
	m, _ = m.Update(key("/"))
	if out := ansi.Strip(m.View()); strings.Contains(out, "Search:") {
		t.Errorf("/ while an action is asking should not open a search:\n%s", out)
	}
}

func TestLogSearchNeedsLoadedLogs(t *testing.T) {
	loading := NewAppDetailModel("my-app", testDetailStyles(), 120, 24)
	loading.activeTab = appLogsTab
	if m := typeInto(t, loading, "/"); m.ClaimsKey("q") {
		t.Error("/ should not open a search while the logs are loading, when it would not be visible")
	}
	failed, _ := loading.Update(msg.AppLogsResultMsg{Resource: msg.Resource{Name: "my-app"}, Options: loading.LogOptions(), Err: errors.New("boom")})
	if m := typeInto(t, failed, "/"); m.ClaimsKey("q") {
		t.Error("/ should not open a search over an error")
	}
}

func TestLogSearchEscClearsWhileReloading(t *testing.T) {
	m := typeInto(t, searchModel(), "/", "e", "r", "enter")
	m, _ = m.Update(key("l")) // new limit: the logs reload
	if m = typeInto(t, m, "esc"); m.ClaimsKey("esc") {
		t.Error("esc should clear an applied search even while the logs reload")
	}
}
