//go:build gui && vte

package gui

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/dostrow/e9s/internal/config"
)

// TestOperationSessionsSurviveNavigation checks that an operation terminal
// keeps running when the user navigates away, can be reopened, and only
// goes away on disconnect. It maps real windows (see the palette test).
func TestOperationSessionsSurviveNavigation(t *testing.T) {
	if os.Getenv("E9S_GUI_WINDOW_TESTS") == "" {
		t.Skip("set E9S_GUI_WINDOW_TESTS=1 to run tests that map windows")
	}
	if !gtk.InitCheck() {
		t.Skip("GTK display unavailable")
	}
	t.Setenv("XDG_STATE_HOME", t.TempDir())

	app := gtk.NewApplication("io.github.dostrow.e9s.sessiontest", gio.ApplicationNonUnique)
	var failures []string
	fail := func(msg string) { failures = append(failures, msg) }
	app.ConnectActivate(func() {
		installStyles()
		w := newMainWindow(context.Background(), app, Options{Config: &config.Config{}})
		w.window.Present()

		glib.TimeoutAdd(300, func() bool {
			closed := false
			session := w.startOperationSession("Test op", "Test op — here", func(terminal *vteTerminal) error {
				return terminal.Spawn("/bin/sh", []string{"-c", "sleep 30"})
			})
			if session == nil {
				fail("startOperationSession returned nil")
				app.Quit()
				return false
			}
			session.onClose = func() { closed = true }
			w.tofuTerminalSession = session
			if !w.showingTerminal || !w.operationSessionsButton.Visible() {
				fail("new session should be shown and the Sessions button visible")
			}

			w.resetWorkspaceForBrowserChange()
			if w.showingTerminal || !session.terminal.Running() || len(w.operationSessions) != 1 {
				fail("navigating away should hide the session and leave it running")
			}
			if !w.tofuActionPending {
				fail("a running OpenTofu terminal should stay pending across navigation")
			}
			found := false
			for _, c := range w.paletteCommands() {
				if c.ID == "session."+session.page && strings.Contains(c.Title, "Test op") {
					found = true
				}
			}
			if !found {
				fail("palette should list the open session")
			}

			w.reopenOperationSession(session)
			if !w.showingTerminal || w.activeOperation != session {
				fail("reopening should show the session")
			}

			w.closeOperationSession(session, false)
			if w.showingTerminal || len(w.operationSessions) != 0 || w.operationSessionsButton.Visible() || !closed {
				fail("disconnect should remove the session, hide the button, and run onClose")
			}
			app.Quit()
			return false
		})
	})
	app.Run(nil)
	for _, f := range failures {
		t.Error(f)
	}
}
