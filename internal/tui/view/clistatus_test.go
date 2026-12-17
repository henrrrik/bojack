package view

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/henrrrik/bojack/internal/msg"
	"github.com/henrrrik/bojack/internal/runway"
)

var errLoggedOut = &runway.CLIError{Message: "Unauthorized: Please login first", Err: errors.New("exit status 1")}

func menuWith(status msg.CLIStatusMsg) string {
	m, _ := NewMainMenuModel().Update(status)
	return ansi.Strip(m.View())
}

func TestMainMenuShowsCLIVersionAndPath(t *testing.T) {
	v := menuWith(msg.CLIStatusMsg{Info: runway.CLIInfo{Version: "1.49.2", Path: "/opt/bin/runway"}})
	if !strings.Contains(v, "runway 1.49.2") || !strings.Contains(v, "/opt/bin/runway") {
		t.Errorf("menu should show the CLI version and path:\n%s", v)
	}
	if strings.Contains(v, "runway login") {
		t.Errorf("a logged-in menu should not mention logging in:\n%s", v)
	}
	if before := ansi.Strip(NewMainMenuModel().View()); strings.Contains(before, "runway ") {
		t.Errorf("menu should show no CLI line before the check finishes:\n%s", before)
	}
}

func TestMainMenuSaysWhenNotLoggedIn(t *testing.T) {
	v := menuWith(msg.CLIStatusMsg{Info: runway.CLIInfo{Version: "1.49.2"}, NotLoggedIn: true})
	if !strings.Contains(v, "Not logged in") || !strings.Contains(v, "runway login") {
		t.Errorf("menu should say how to log in:\n%s", v)
	}
	m, _ := NewMainMenuModel().Update(msg.CLIStatusMsg{NotLoggedIn: true})
	m, _ = m.Update(msg.CLIStatusMsg{Info: runway.CLIInfo{Version: "1.49.2"}})
	if strings.Contains(ansi.Strip(m.View()), "Not logged in") {
		t.Error("a later check that finds a session should clear the notice")
	}
}

func TestMainMenuSaysWhenCLIMissing(t *testing.T) {
	v := menuWith(msg.CLIStatusMsg{Err: &exec.Error{Name: "runway", Err: exec.ErrNotFound}})
	if !strings.Contains(v, "not found on your PATH") || !strings.Contains(v, "runway.horse") {
		t.Errorf("menu should say the CLI is missing and where to get it:\n%s", v)
	}
	v = menuWith(msg.CLIStatusMsg{Err: errors.New("boom")})
	if !strings.Contains(v, "boom") {
		t.Errorf("menu should show any other failure of the check:\n%s", v)
	}
}

// cliRunner fakes the two calls the CLI check makes.
type cliRunner struct {
	runway.Runner
	info    runway.CLIInfo
	infoErr error
	listErr error
	lists   int
}

func (c *cliRunner) CLIInfo(context.Context) (runway.CLIInfo, error) { return c.info, c.infoErr }

func (c *cliRunner) AppList(context.Context) ([]runway.AppListEntry, error) {
	c.lists++
	return nil, c.listErr
}

func TestFetchCLIStatus(t *testing.T) {
	info := runway.CLIInfo{Version: "1.49.2", Path: "/opt/bin/runway"}
	tests := []struct {
		name   string
		runner *cliRunner
		want   msg.CLIStatusMsg
		lists  int
	}{
		{"logged in", &cliRunner{info: info}, msg.CLIStatusMsg{Info: info}, 1},
		{"logged out", &cliRunner{info: info, listErr: errLoggedOut}, msg.CLIStatusMsg{Info: info, NotLoggedIn: true}, 1},
		{"other list error", &cliRunner{info: info, listErr: errors.New("timeout")}, msg.CLIStatusMsg{Info: info}, 1},
	}
	for _, tt := range tests {
		got := FetchCLIStatus(context.Background(), tt.runner)().(msg.CLIStatusMsg)
		if got != tt.want || tt.runner.lists != tt.lists {
			t.Errorf("%s: status = %+v after %d list calls, want %+v after %d", tt.name, got, tt.runner.lists, tt.want, tt.lists)
		}
	}
	missing := &cliRunner{infoErr: &exec.Error{Name: "runway", Err: exec.ErrNotFound}}
	got := FetchCLIStatus(context.Background(), missing)().(msg.CLIStatusMsg)
	if !runway.IsNotInstalled(got.Err) || got.NotLoggedIn || missing.lists != 0 {
		t.Errorf("a missing CLI should be reported without a login check, got %+v after %d list calls", got, missing.lists)
	}
}

func TestErrorText(t *testing.T) {
	if got := errorText(errLoggedOut); !strings.HasPrefix(got, "Unauthorized: Please login first") || !strings.Contains(got, "runway login") {
		t.Errorf("a logged-out error should keep the CLI's message and add the fix, got %q", got)
	}
	missing := &exec.Error{Name: "runway", Err: exec.ErrNotFound}
	if got := errorText(missing); !strings.HasPrefix(got, missing.Error()) || !strings.Contains(got, "runway.horse") {
		t.Errorf("a missing CLI should keep the error and say where to get it, got %q", got)
	}
	if got := errorText(errors.New("app not found")); got != "app not found" {
		t.Errorf("other errors should be shown as they are, got %q", got)
	}
}

func TestViewsExplainLoggedOutErrors(t *testing.T) {
	styles := testDetailStyles()
	list, _ := NewAppListModel(styles, 100, 30).Update(msg.ListResultMsg[runway.AppListEntry]{Err: errLoggedOut})
	app, _ := NewAppDetailModel("a", styles, 100, 30).Update(msg.AppDetailResultMsg{Resource: msg.Resource{Name: "a"}, Err: errLoggedOut})
	svc, _ := NewServiceDetailModel("s", styles, 100, 30).Update(msg.ServiceDetailResultMsg{Resource: msg.Resource{Name: "s"}, Err: errLoggedOut})
	item, _ := NewVolumeDetailModel("v", styles, 100, 30).Update(msg.ItemResultMsg[runway.Volume]{Resource: msg.Resource{Name: "v"}, Err: errLoggedOut})
	for name, v := range map[string]string{"list": list.View(), "app": app.View(), "service": svc.View(), "item": item.View()} {
		if out := ansi.Strip(v); !strings.Contains(out, "Please login first") || !strings.Contains(out, "runway login") {
			t.Errorf("%s view should explain a logged-out error:\n%s", name, out)
		}
	}
}
