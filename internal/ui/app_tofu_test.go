package ui

import (
	"errors"
	"strings"
	"testing"

	"github.com/dostrow/e9s/internal/tofu"
	"github.com/dostrow/e9s/internal/ui/views"
)

func TestConfirmTofuApplyUsesReviewedPlanSummary(t *testing.T) {
	t.Parallel()

	app := App{
		state:        viewTofuPlan,
		tofuDir:      "/infra/prod",
		tofuPlanFile: "/tmp/reviewed.tfplan",
		tofuPlanView: views.NewTofuPlan("/infra/prod").SetPlan(&tofu.PlanResult{CreateCount: 2, DeleteCount: 1}),
	}
	updated, _ := app.confirmTofuApply()
	if !updated.confirm.Active || updated.confirm.Action != ConfirmTofuApply {
		t.Fatalf("confirm = %+v", updated.confirm)
	}
	if !strings.Contains(updated.confirm.Message, "2 to create, 1 to delete") {
		t.Fatalf("confirmation missing plan summary: %q", updated.confirm.Message)
	}
}

func TestConfirmTofuInitDescribesWorkspaceEffects(t *testing.T) {
	t.Parallel()

	updated, _ := (App{tofuDir: "/infra/prod"}).confirmTofuInit()
	if updated.confirm.Action != ConfirmTofuInit || !strings.Contains(updated.confirm.Message, "dependency lock file") {
		t.Fatalf("confirm = %+v", updated.confirm)
	}
}

func TestTofuForceUnlockPrefillsLockIDAndConfirms(t *testing.T) {
	t.Parallel()

	app := App{tofuDir: "/infra/prod", err: errors.New("Error acquiring the state lock\n\nLock Info:\n  ID:        abc-123\n")}
	prompted, _ := app.promptTofuForceUnlock()
	if prompted.input.Action != InputTofuUnlockID || prompted.input.input.Value() != "abc-123" {
		t.Fatalf("input = %+v", prompted.input)
	}
	confirmed, _ := prompted.confirmTofuForceUnlock(" abc-123 ")
	if confirmed.confirm.Action != ConfirmTofuUnlock || confirmed.tofuUnlockID != "abc-123" || !strings.Contains(confirmed.confirm.Message, "abc-123") {
		t.Fatalf("confirm = %+v, id = %q", confirmed.confirm, confirmed.tofuUnlockID)
	}
}
