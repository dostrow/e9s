package tofu

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestNewRunnerRejectsEmptyWorkspace(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := NewRunner("  "); err == nil || !strings.Contains(err.Error(), "workspace path is required") {
		t.Fatalf("NewRunner error = %v", err)
	}
}

func TestParseResourceAddress(t *testing.T) {
	t.Parallel()

	resource := ParseResourceAddress("module.network.module.private.aws_subnet.this[0]")
	if resource.Module != "module.network.module.private" || resource.Type != "aws_subnet" || resource.Name != "this[0]" {
		t.Fatalf("ParseResourceAddress = %+v", resource)
	}
}

func TestRunnerHonorsCanceledContext(t *testing.T) {
	t.Parallel()

	workdir := t.TempDir()
	runner := &Runner{
		Dir: workdir, Binary: "tofu",
		runContextOverride: func(ctx context.Context, _ ...string) (string, error) {
			return "", ctx.Err()
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := runner.StateListContext(ctx); err == nil || !strings.Contains(err.Error(), "context canceled") {
		t.Fatalf("StateListContext error = %v", err)
	}
}

func TestApplyCommandUsesReviewedPlan(t *testing.T) {
	t.Parallel()

	runner := &Runner{Dir: "/work/tofu", Binary: "/usr/bin/tofu"}
	command := runner.ApplyCommand("/tmp/reviewed.tfplan")
	want := []string{"-chdir=/work/tofu", "apply", "-no-color", "/tmp/reviewed.tfplan"}
	if strings.Join(command.Args, "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("ApplyCommand args = %#v, want %#v", command.Args, want)
	}
}

func TestPlanJSONSavedPreservesPlanFile(t *testing.T) {
	t.Parallel()

	workdir := t.TempDir()
	runner := &Runner{
		Dir: workdir, Binary: "tofu",
		runContextOverride: func(_ context.Context, args ...string) (string, error) {
			switch args[0] {
			case "plan":
				for _, argument := range args[1:] {
					if planPath, found := strings.CutPrefix(argument, "-out="); found {
						return "", os.WriteFile(planPath, []byte("planned\n"), 0o600)
					}
				}
				return "", fmt.Errorf("missing -out flag")
			case "show":
				return `{"format_version":"1.2"}` + "\n", nil
			default:
				return "", fmt.Errorf("unexpected arguments: %v", args)
			}
		},
	}

	jsonOut, planFile, err := runner.PlanJSONSaved()
	if err != nil {
		t.Fatalf("PlanJSONSaved: %v", err)
	}
	if strings.TrimSpace(jsonOut) != `{"format_version":"1.2"}` {
		t.Fatalf("jsonOut = %q", jsonOut)
	}
	if planFile == "" {
		t.Fatal("planFile should not be empty")
	}
	t.Cleanup(func() { _ = os.Remove(planFile) })
	if _, err := os.Stat(planFile); err != nil {
		t.Fatalf("saved plan file missing: %v", err)
	}
	if filepath.Dir(planFile) == workdir {
		t.Fatalf("plan file should be created outside the workspace, got %q", planFile)
	}
}

func TestVariablesDocumentCreatesAndUpdatesAtomically(t *testing.T) {
	t.Parallel()

	workspace := t.TempDir()
	document, err := ReadVariables(context.Background(), workspace)
	if err != nil {
		t.Fatalf("ReadVariables missing file: %v", err)
	}
	if document.Exists || document.Content != "" || document.Revision != missingRevision {
		t.Fatalf("missing VariablesDocument = %+v", document)
	}

	saved, err := SaveVariables(context.Background(), document, "region = \"us-east-2\"\n")
	if err != nil {
		t.Fatalf("SaveVariables create: %v", err)
	}
	if !saved.Exists || saved.Revision == missingRevision {
		t.Fatalf("saved VariablesDocument = %+v", saved)
	}
	info, err := os.Stat(filepath.Join(workspace, VariablesFilename))
	if err != nil {
		t.Fatalf("stat created variables file: %v", err)
	}
	if got := info.Mode().Perm(); runtime.GOOS != "windows" && got != 0o600 {
		t.Fatalf("created variables mode = %o, want 600", got)
	}

	updated, err := SaveVariables(context.Background(), saved, "region = \"us-west-2\"\n")
	if err != nil {
		t.Fatalf("SaveVariables update: %v", err)
	}
	if updated.Content != "region = \"us-west-2\"\n" || updated.Revision == saved.Revision {
		t.Fatalf("updated VariablesDocument = %+v", updated)
	}
	if matches, err := filepath.Glob(filepath.Join(workspace, ".terraform.tfvars.e9s-*")); err != nil || len(matches) != 0 {
		t.Fatalf("temporary files after save = %v, %v", matches, err)
	}
}

func TestSaveVariablesRejectsStaleDocument(t *testing.T) {
	t.Parallel()

	workspace := t.TempDir()
	path := filepath.Join(workspace, VariablesFilename)
	if err := os.WriteFile(path, []byte("value = 1\n"), 0o640); err != nil {
		t.Fatalf("write variables: %v", err)
	}
	document, err := ReadVariables(context.Background(), workspace)
	if err != nil {
		t.Fatalf("ReadVariables: %v", err)
	}
	if err := os.WriteFile(path, []byte("value = 2\n"), 0o640); err != nil {
		t.Fatalf("modify variables: %v", err)
	}
	if _, err := SaveVariables(context.Background(), document, "value = 3\n"); err == nil || !strings.Contains(err.Error(), "changed on disk") {
		t.Fatalf("SaveVariables stale error = %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "value = 2\n" {
		t.Fatalf("stale save changed file to %q, %v", data, err)
	}
}

func TestSaveVariablesPreservesExistingPermissions(t *testing.T) {
	t.Parallel()

	workspace := t.TempDir()
	path := filepath.Join(workspace, VariablesFilename)
	if err := os.WriteFile(path, []byte("value = 1\n"), 0o640); err != nil {
		t.Fatalf("write variables: %v", err)
	}
	document, err := ReadVariables(context.Background(), workspace)
	if err != nil {
		t.Fatalf("ReadVariables: %v", err)
	}
	if _, err := SaveVariables(context.Background(), document, "value = 2\n"); err != nil {
		t.Fatalf("SaveVariables: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat variables: %v", err)
	}
	if got := info.Mode().Perm(); runtime.GOOS != "windows" && got != 0o640 {
		t.Fatalf("updated variables mode = %o, want 640", got)
	}
}

func TestVariablesRejectsSymlink(t *testing.T) {
	t.Parallel()

	workspace := t.TempDir()
	target := filepath.Join(t.TempDir(), "outside.tfvars")
	if err := os.WriteFile(target, []byte("secret = true\n"), 0o600); err != nil {
		t.Fatalf("write symlink target: %v", err)
	}
	if err := os.Symlink(target, filepath.Join(workspace, VariablesFilename)); err != nil {
		t.Fatalf("create variables symlink: %v", err)
	}
	if _, err := ReadVariables(context.Background(), workspace); err == nil || !strings.Contains(err.Error(), "symbolic links") {
		t.Fatalf("ReadVariables symlink error = %v", err)
	}
}

func TestVariablesHonorCanceledContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ReadVariables(ctx, t.TempDir()); err == nil || !strings.Contains(err.Error(), "context canceled") {
		t.Fatalf("ReadVariables canceled error = %v", err)
	}
}

func TestForceUnlock(t *testing.T) {
	t.Parallel()

	var got []string
	runner := &Runner{Dir: t.TempDir(), Binary: "tofu", runContextOverride: func(_ context.Context, args ...string) (string, error) {
		got = args
		return "unlocked", nil
	}}
	if _, err := runner.ForceUnlockContext(context.Background(), " abc-123 "); err != nil {
		t.Fatalf("ForceUnlockContext: %v", err)
	}
	if strings.Join(got, " ") != "force-unlock -force abc-123" {
		t.Fatalf("args = %v", got)
	}
	for _, bad := range []string{"", "-force", "a b"} {
		if _, err := runner.ForceUnlockContext(context.Background(), bad); err == nil {
			t.Fatalf("ForceUnlockContext(%q) accepted an invalid lock ID", bad)
		}
	}
}

func TestLockIDFromError(t *testing.T) {
	t.Parallel()

	message := "Error: Error acquiring the state lock\n\nLock Info:\n  ID:        9db590f1-b6fe-c5f2-2678-8804f089deba\n  Path:      bucket/key\n"
	if id := LockIDFromError(message); id != "9db590f1-b6fe-c5f2-2678-8804f089deba" {
		t.Fatalf("LockIDFromError = %q", id)
	}
	if id := LockIDFromError("plan failed: something else"); id != "" {
		t.Fatalf("LockIDFromError = %q, want empty", id)
	}
}
