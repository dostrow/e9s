//go:build gui

package gui

import (
	"fmt"
	"html"
	"slices"
	"strings"

	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/dostrow/e9s/internal/model"
)

// operationSession is a shell launched by an action (ECS Exec, Session
// Manager, plugin, OpenTofu). It keeps running while the user navigates
// elsewhere and lives until they disconnect it deliberately.
type operationSession struct {
	page        string
	pane        *gtk.Box
	terminal    *vteTerminal
	title       *gtk.Label
	description string
	onClose     func()
	closed      bool
}

func (w *mainWindow) buildOperationSessionsButton() *gtk.MenuButton {
	button := gtk.NewMenuButton()
	button.SetLabel("Sessions")
	button.SetTooltipText("Return to an operation terminal that is still open")
	button.SetVisible(false)
	list := gtk.NewBox(gtk.OrientationVertical, 4)
	popover := gtk.NewPopover()
	popover.SetChild(list)
	popover.ConnectShow(func() {
		for child := list.FirstChild(); child != nil; child = list.FirstChild() {
			list.Remove(child)
		}
		for _, session := range w.operationSessions {
			item := gtk.NewButtonWithLabel(operationSessionLabel(session))
			item.AddCSSClass("flat")
			item.ConnectClicked(func() {
				popover.Popdown()
				w.reopenOperationSession(session)
			})
			list.Append(item)
		}
	})
	button.SetPopover(popover)
	return button
}

func operationSessionLabel(session *operationSession) string {
	if session.terminal.Running() {
		return "● " + session.title.Label()
	}
	return session.title.Label()
}

// newStyledTerminal creates a terminal with the user's scrollback, font,
// zoom, and palette applied.
func (w *mainWindow) newStyledTerminal(zoom int) *vteTerminal {
	terminal := newVTETerminal()
	terminal.SetScrollbackLines(w.configuredTerminalScrollbackLines())
	terminal.SetFontScale(float64(zoom) / 100)
	if w.options.Config != nil {
		terminal.SetFont(strings.TrimSpace(w.options.Config.GUI.Appearance.MonospaceFont))
	}
	terminal.SetPalette(w.currentSemanticPalette(w.window.StyleContext()))
	return terminal
}

// startOperationSession spawns a new operation terminal and shows it. It
// returns nil (with the error in the status bar) when spawning fails.
func (w *mainWindow) startOperationSession(description, title string, spawn func(*vteTerminal) error) *operationSession {
	terminal := w.newStyledTerminal(w.workspaceZoom)
	if err := spawn(terminal); err != nil {
		w.setStatus(err.Error(), true)
		return nil
	}
	w.operationSessionSeq++
	session := &operationSession{
		page:        fmt.Sprintf("terminal-%d", w.operationSessionSeq),
		terminal:    terminal,
		title:       gtk.NewLabel(title),
		description: description,
	}
	back := gtk.NewButtonWithLabel("Back")
	back.SetTooltipText("Leave the session running; return to it from Sessions")
	back.ConnectClicked(w.hideOperationSession)
	disconnect := gtk.NewButtonWithLabel("Disconnect")
	disconnect.AddCSSClass("destructive-action")
	disconnect.ConnectClicked(func() { w.confirmCloseOperationSession(session) })
	session.title.SetXAlign(0)
	session.title.SetHExpand(true)
	session.title.AddCSSClass("breadcrumb")
	toolbar := gtk.NewBox(gtk.OrientationHorizontal, 8)
	toolbar.AddCSSClass("log-toolbar")
	toolbar.Append(back)
	toolbar.Append(disconnect)
	toolbar.Append(session.title)
	session.pane = gtk.NewBox(gtk.OrientationVertical, 0)
	session.pane.Append(toolbar)
	session.pane.Append(terminal.Widget())
	w.detailStack.AddNamed(session.pane, session.page)
	w.operationSessions = append(w.operationSessions, session)
	w.operationSessionsButton.SetVisible(true)
	w.showOperationSession(session)
	return session
}

func (w *mainWindow) showOperationSession(session *operationSession) {
	if w.logCancel != nil && w.showingLogs {
		w.logCancel()
		w.logGeneration++
	}
	w.showingLogs = false
	w.showingMetrics = false
	w.showingTerminal = true
	w.activeOperation = session
	w.detailStack.SetVisibleChildName(session.page)
}

func (w *mainWindow) reopenOperationSession(session *operationSession) {
	if session.closed {
		return
	}
	if w.showingEditor {
		w.setStatus("Close the editor before switching to a terminal session", false)
		return
	}
	w.showOperationSession(session)
	session.terminal.GrabFocus()
}

// hideOperationSession returns to the detail view and leaves the session
// running in the background.
func (w *mainWindow) hideOperationSession() {
	if !w.showingTerminal {
		return
	}
	w.showingTerminal = false
	w.activeOperation = nil
	w.detailStack.SetVisibleChildName("detail")
}

func (w *mainWindow) confirmCloseOperationSession(session *operationSession) {
	if !session.terminal.Running() {
		w.closeOperationSession(session, true)
		return
	}
	dialog := gtk.NewMessageDialog(&w.window.Window, gtk.DialogModal, gtk.MessageQuestion, gtk.ButtonsYesNo)
	dialog.SetTitle("Disconnect terminal session")
	dialog.SetMarkup("Disconnect <b>" + html.EscapeString(valueOrDash(session.description)) + "</b>?")
	dialog.SetDefaultResponse(int(gtk.ResponseNo))
	dialog.SetDestroyWithParent(true)
	dialog.ConnectResponse(func(response int) {
		dialog.Destroy()
		if response == int(gtk.ResponseYes) {
			w.closeOperationSession(session, true)
		}
	})
	dialog.Present()
}

func (w *mainWindow) closeOperationSession(session *operationSession, updateStatus bool) {
	if session.closed {
		return
	}
	session.closed = true
	session.terminal.Stop()
	if w.activeOperation == session {
		w.hideOperationSession()
	}
	w.detailStack.Remove(session.pane)
	w.operationSessions = slices.DeleteFunc(w.operationSessions, func(s *operationSession) bool { return s == session })
	w.operationSessionsButton.SetVisible(len(w.operationSessions) > 0)
	if updateStatus {
		w.setStatus(valueOrDash(session.description)+" disconnected", false)
	}
	if session.onClose != nil {
		session.onClose()
	}
}

func (w *mainWindow) openExec() {
	if !vteAvailable() || w.selectedTask == "" {
		return
	}
	task, found := findTask(w.allTasks, w.selectedTask)
	if !found {
		w.setStatus("The selected task is no longer available", true)
		return
	}
	if w.currentPage == pageTasks {
		if service, found := findService(w.allServices, w.selectedService); found && !service.EnableExecuteCommand {
			w.setStatus("ECS Exec is not enabled on service "+service.Name, true)
			return
		}
	}
	names := taskContainerNames(task)
	if len(names) == 0 {
		w.setStatus("The selected task has no containers", true)
		return
	}
	if len(names) == 1 {
		w.promptExecCommand(task, names[0])
		return
	}

	selector := gtk.NewDropDownFromStrings(names)
	dialog := gtk.NewDialogWithFlags("Choose a container", &w.window.Window, gtk.DialogModal)
	dialog.SetDestroyWithParent(true)
	content := dialog.ContentArea()
	content.SetSpacing(12)
	content.SetMarginTop(16)
	content.SetMarginBottom(16)
	content.SetMarginStart(16)
	content.SetMarginEnd(16)
	content.Append(gtk.NewLabel("Open ECS Exec in container:"))
	content.Append(selector)
	dialog.AddButton("Cancel", int(gtk.ResponseCancel))
	dialog.AddButton("Continue", int(gtk.ResponseOK))
	dialog.ConnectResponse(func(response int) {
		selected := -1
		if response == int(gtk.ResponseOK) {
			selected = int(selector.Selected())
		}
		dialog.Destroy()
		if selected >= 0 && selected < len(names) {
			w.promptExecCommand(task, names[selected])
		}
	})
	dialog.Present()
}

func (w *mainWindow) promptExecCommand(task model.Task, container string) {
	dialog := gtk.NewDialogWithFlags("ECS Exec command", &w.window.Window, gtk.DialogModal)
	dialog.SetDestroyWithParent(true)
	content := dialog.ContentArea()
	content.SetSpacing(12)
	content.SetMarginTop(16)
	content.SetMarginBottom(16)
	content.SetMarginStart(16)
	content.SetMarginEnd(16)
	label := gtk.NewLabel("Interactive command for " + container)
	label.SetXAlign(0)
	command := gtk.NewEntry()
	command.SetText("/bin/sh")
	command.SetActivatesDefault(true)
	command.SetHExpand(true)
	content.Append(label)
	content.Append(command)
	dialog.AddButton("Cancel", int(gtk.ResponseCancel))
	dialog.AddButton("Connect", int(gtk.ResponseOK))
	dialog.SetDefaultResponse(int(gtk.ResponseOK))
	dialog.ConnectResponse(func(response int) {
		value := command.Text()
		dialog.Destroy()
		if response == int(gtk.ResponseOK) {
			w.startExec(task, container, value)
		}
	})
	dialog.Present()
}

func (w *mainWindow) startExec(task model.Task, container, command string) {
	cluster := w.selectedCluster
	ctx, generation := w.startRequest("Starting ECS Exec session…")
	go func() {
		launch, err := w.options.ECS.PrepareExecSession(ctx, cluster, task, container, command)
		w.finishRequestWithStatus(ctx, generation, err, "ECS Exec connected to "+shortID(task.TaskID)+" / "+container, func() {
			w.startOperationSession("ECS Exec for "+shortID(task.TaskID)+" / "+container,
				fmt.Sprintf("ECS Exec — %s / %s — %s", shortID(task.TaskID), container, command),
				func(terminal *vteTerminal) error { return terminal.Spawn(launch.Executable, launch.Args) })
		})
	}()
}
