package ui

import (
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/dostrow/e9s/internal/tofu"
	"github.com/dostrow/e9s/internal/ui/views"
)

// --- OpenTofu ---

func (a App) promptTofuBrowser() (App, tea.Cmd) {
	saved := a.cfg.TofuDirs
	if len(saved) == 0 {
		cwd, _ := os.Getwd()
		a.pathInput = &PathInput{}
		pi := NewPathInput(InputTofuDir, "OpenTofu directory path", cwd+"/")
		a.pathInput = &pi
		return a, nil
	}
	items := make([]string, 0, len(saved)+1)
	for _, d := range saved {
		label := d.Name
		dir := d.Dir
		if len(dir) > 40 {
			dir = "..." + dir[len(dir)-37:]
		}
		label += fmt.Sprintf("  (%s)", dir)
		items = append(items, label)
	}
	savedCount := len(items)
	items = append(items, "[enter a directory path]")
	a.picker = NewPickerWithDelete(PickerTofuDir, "Select OpenTofu workspace", items, savedCount)
	return a, nil
}

func (a App) openTofuResources(dir string) (App, tea.Cmd) {
	if dir != a.tofuDir {
		a.cleanupTofuPlanFile()
	}
	a.mode = modeTofu
	a.state = viewTofuResources
	a.tofuDir = dir
	a.tofuResourcesView = views.NewTofuResources(dir)
	a.tofuResourcesView = a.tofuResourcesView.SetSize(a.width-3, a.height-6)
	a.loading = true
	ctx := a.ctx
	tofuService := a.tofu
	return a, func() tea.Msg {
		resources, err := tofuService.Resources(ctx, dir)
		if err != nil {
			return errMsg{fmt.Errorf("state list: %w", err)}
		}
		return tofuResourcesLoadedMsg{resources}
	}
}

func (a App) openTofuStateDetail() (App, tea.Cmd) {
	res := a.tofuResourcesView.SelectedResource()
	if res == nil {
		return a, nil
	}
	a.state = viewTofuStateDetail
	a.tofuStateDetailView = views.NewTofuStateDetail(res.Address)
	a.tofuStateDetailView = a.tofuStateDetailView.SetSize(a.width-3, a.height-6)
	a.loading = true
	dir := a.tofuDir
	addr := res.Address
	ctx := a.ctx
	tofuService := a.tofu
	return a, func() tea.Msg {
		output, err := tofuService.State(ctx, dir, addr)
		if err != nil {
			return errMsg{err}
		}
		return tofuStateDetailMsg{output}
	}
}

func (a App) runTofuPlan() (App, tea.Cmd) {
	dir := a.tofuDir
	a.state = viewTofuPlan
	a.tofuPlanView = views.NewTofuPlan(dir)
	a.tofuPlanView = a.tofuPlanView.SetSize(a.width-3, a.height-6)
	a.loading = true
	ctx := a.ctx
	tofuService := a.tofu
	return a, func() tea.Msg {
		plan, planFile, err := tofuService.Plan(ctx, dir)
		if err != nil {
			return errMsg{err}
		}
		return tofuPlanLoadedMsg{plan: plan, planFile: planFile}
	}
}

func (a App) openTofuPlanDetail() (App, tea.Cmd) {
	change := a.tofuPlanView.SelectedChange()
	if change == nil {
		return a, nil
	}
	a.state = viewTofuPlanDetail
	a.tofuPlanDetailView = views.NewTofuPlanDetail(change)
	a.tofuPlanDetailView = a.tofuPlanDetailView.SetSize(a.width-3, a.height-6)
	return a, nil
}

func (a App) runTofuApply() (App, tea.Cmd) {
	dir := a.tofuDir
	command, err := a.tofu.ApplyCommand(dir, func() string {
		if a.state == viewTofuPlan {
			return a.tofuPlanFile
		}
		return ""
	}())
	if err != nil {
		a.err = err
		return a, nil
	}
	wrap := NewExecWrap(command.Executable, command.Args)
	return a, tea.Exec(wrap, func(err error) tea.Msg {
		if err != nil {
			return tofuApplyDoneMsg{fmt.Sprintf("Apply finished with error: %v", err)}
		}
		return tofuApplyDoneMsg{"Apply completed successfully"}
	})
}

func (a App) confirmTofuApply() (App, tea.Cmd) {
	message := fmt.Sprintf("Run apply in %s?", a.tofuDir)
	if a.state == viewTofuPlan && a.tofuPlanFile != "" && a.tofuPlanView.Plan() != nil {
		message = fmt.Sprintf("Apply this reviewed plan (%s)?", tofu.FormatPlanSummary(a.tofuPlanView.Plan()))
	}
	a.confirm = NewConfirm(ConfirmTofuApply, message)
	return a, nil
}

func (a *App) cleanupTofuPlanFile() {
	a.cleanupTofuPlanFileExcept("")
}

func (a *App) cleanupTofuPlanFileExcept(keep string) {
	if a.tofuPlanFile == "" || a.tofuPlanFile == keep {
		a.tofuPlanFile = keep
		return
	}
	a.tofu.CleanupPlan(a.tofuPlanFile)
	a.tofuPlanFile = keep
}

func (a App) runTofuInit() (App, tea.Cmd) {
	dir := a.tofuDir
	a.loading = true
	ctx := a.ctx
	tofuService := a.tofu
	return a, func() tea.Msg {
		_, err := tofuService.Init(ctx, dir)
		if err != nil {
			return errMsg{err}
		}
		return tofuInitDoneMsg{"Init completed successfully"}
	}
}

func (a App) confirmTofuInit() (App, tea.Cmd) {
	a.confirm = NewConfirm(ConfirmTofuInit,
		fmt.Sprintf("Run init in %s? This may update providers, modules, and the dependency lock file.", a.tofuDir))
	return a, nil
}

func (a App) promptTofuForceUnlock() (App, tea.Cmd) {
	lockID := ""
	if a.err != nil {
		lockID = tofu.LockIDFromError(a.err.Error())
	}
	a.input = NewInput(InputTofuUnlockID, "Lock ID to force unlock (from the lock error's Lock Info)", lockID)
	return a, nil
}

func (a App) confirmTofuForceUnlock(lockID string) (App, tea.Cmd) {
	a.tofuUnlockID = strings.TrimSpace(lockID)
	if a.tofuUnlockID == "" {
		return a, nil
	}
	a.confirm = NewConfirm(ConfirmTofuUnlock, fmt.Sprintf(
		"Force unlock state lock %s in %s? Only do this if no other plan or apply is running; unlocking active state can corrupt it.",
		a.tofuUnlockID, a.tofuDir))
	return a, nil
}

func (a App) runTofuForceUnlock() (App, tea.Cmd) {
	dir, lockID := a.tofuDir, a.tofuUnlockID
	a.loading = true
	ctx := a.ctx
	tofuService := a.tofu
	return a, func() tea.Msg {
		if _, err := tofuService.ForceUnlock(ctx, dir, lockID); err != nil {
			return errMsg{err}
		}
		return tofuUnlockDoneMsg{"Removed state lock " + lockID}
	}
}

func (a App) saveTofuDir() (App, tea.Cmd) {
	dir := a.tofuDir
	if dir == "" {
		return a, nil
	}
	a.input = NewInput(InputTofuSaveName,
		fmt.Sprintf("Save workspace %q — enter a name", dir), "")
	return a, nil
}

func (a App) doSaveTofuDir(name string) (App, tea.Cmd) {
	a.cfg.AddTofuDir(name, a.tofuDir)
	if err := a.cfg.Save(); err != nil {
		a.err = err
		return a, nil
	}
	a.flashMessage = fmt.Sprintf("Saved workspace as %q", name)
	a.flashExpiry = time.Now().Add(5 * time.Second)
	return a, nil
}

func (a App) refreshTofuResources() tea.Cmd {
	dir := a.tofuDir
	ctx := a.ctx
	tofuService := a.tofu
	return func() tea.Msg {
		resources, err := tofuService.Resources(ctx, dir)
		if err != nil {
			return errMsg{err}
		}
		return tofuResourcesLoadedMsg{resources}
	}
}
