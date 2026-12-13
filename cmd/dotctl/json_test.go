package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Use pointers for required fields whose zero value is a valid result.
type machineResult struct {
	OK       *bool
	Command  string
	ExitCode *int
	Error    string
	App      string
	Apps     []json.RawMessage
	ID       string
	Blocked  *bool
	Pending  *bool
	Diff     string
	Token    string
}

func machineCall(t *testing.T, want int, args ...string) machineResult {
	t.Helper()
	var stdout bytes.Buffer
	err := execute(append(args, "--json"), &stdout)
	var out machineResult
	// Unmarshal the whole buffer to catch stray prompts, logs or a second response.
	if parseErr := json.Unmarshal(stdout.Bytes(), &out); parseErr != nil {
		t.Fatalf("%v: expected a single JSON object, got %q (%v)", args, stdout.String(), parseErr)
	}
	if (err == nil) != (want == 0) || out.OK == nil || *out.OK != (want == 0) ||
		out.ExitCode == nil || *out.ExitCode != want || out.Command != args[0] ||
		(want != 0 && out.Error == "") {
		t.Fatalf("%v: expected exit %d, got %s, error %v", args, want, stdout.String(), err)
	}
	if len(args) > 1 && want == 0 && out.App != args[1] {
		t.Fatalf("%v: unexpected app %q", args, out.App)
	}
	return out
}

func machineFixture(t *testing.T) (source, local string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(root, "repo")
	if err := os.Mkdir(repo, 0700); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(repo, "dotfiles.yaml")
	source, local = filepath.Join(repo, "init.lua"), filepath.Join(root, "host.lua")
	t.Setenv("DOTCTL_CONFIG", config)
	t.Setenv("DOTCTL_HOME", filepath.Join(root, "state"))
	t.Setenv("DOTCTL_TARGET_EDITOR", local)
	machineWrite(t, config, "apps:\n  editor: {source: init.lua, target: ~/host.lua}\n")
	machineWrite(t, source, "from-repo\n")
	machineWrite(t, local, "from-local\n")
	return source, local
}

func machineWrite(t *testing.T, file, text string) {
	t.Helper()
	if err := os.WriteFile(file, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

func machineExpect(t *testing.T, file, want string) {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil || string(data) != want {
		t.Fatalf("%s: got %q (%v), want %q", file, data, err, want)
	}
}

func TestJSONReviewApplyRollback(t *testing.T) {
	_, local := machineFixture(t)
	if len(machineCall(t, 0, "status").Apps) != 1 {
		t.Fatal("expected exactly one enabled app")
	}
	machineCall(t, 1, "plan", "unknown")
	blocked := machineCall(t, 2, "plan", "editor")
	if blocked.ID == "" || blocked.Blocked == nil || !*blocked.Blocked {
		t.Fatal("expected blocked plan with a review ID")
	}
	diff := machineCall(t, 0, "diff", "editor", "init.lua").Diff
	if !strings.Contains(diff, "-from-local") || !strings.Contains(diff, "+from-repo") {
		t.Fatalf("incorrect diff direction: %q", diff)
	}
	machineCall(t, 3, "resolve", "editor", "init.lua", "--repo", "--plan", "stale")
	machineCall(t, 0, "resolve", "editor", "init.lua", "--repo", "--plan", blocked.ID)
	p := machineCall(t, 0, "plan", "editor")
	if p.ID == "" || p.ID == blocked.ID || p.Pending == nil || !*p.Pending || p.Blocked == nil || *p.Blocked {
		t.Fatal("expected a new, actionable plan")
	}
	machineCall(t, 0, "check", "editor")
	machineCall(t, 1, "apply", "editor")
	machineCall(t, 3, "apply", "editor", "--plan", blocked.ID)
	machineExpect(t, local, "from-local\n")
	machineCall(t, 0, "apply", "editor", "--plan", p.ID)
	machineCall(t, 0, "verify", "editor")
	token := machineCall(t, 0, "rollback", "editor").Token
	if token == "" {
		t.Fatal("missing rollback token")
	}
	machineCall(t, 3, "rollback", "editor", "--token", "stale")
	machineExpect(t, local, "from-repo\n")
	machineCall(t, 0, "rollback", "editor", "--token", token)
	machineExpect(t, local, "from-local\n")
	machineCall(t, 3, "rollback", "editor", "--token", token)
}

func TestJSONKeepAndCapture(t *testing.T) {
	source, local := machineFixture(t)
	blocked := machineCall(t, 2, "plan", "editor")
	machineCall(t, 0, "resolve", "editor", "init.lua", "--keep", "--plan", blocked.ID)
	p := machineCall(t, 0, "plan", "editor")
	machineCall(t, 0, "apply", "editor", "--plan", p.ID)
	machineExpect(t, local, "from-local\n")
	preview := machineCall(t, 0, "capture", "editor", "init.lua")
	if preview.ID == "" {
		t.Fatal("missing capture ID")
	}
	machineWrite(t, local, "edited\n")
	machineCall(t, 3, "capture", "editor", "init.lua", "--write", preview.ID)
	current := machineCall(t, 0, "capture", "editor", "init.lua")
	machineExpect(t, source, "from-repo\n")
	machineCall(t, 0, "capture", "editor", "init.lua", "--write", current.ID)
	machineExpect(t, source, "edited\n")
	machineCall(t, 0, "verify", "editor")
}
