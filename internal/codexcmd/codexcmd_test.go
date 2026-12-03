package codexcmd

import (
	"runtime"
	"strings"
	"testing"
)

func TestActivationCommand(t *testing.T) {
	cmd := Activation("helmx")
	if cmd == nil || len(cmd.Args) == 0 {
		t.Fatal("Activation returned an empty command")
	}
	if runtime.GOOS == "windows" {
		if cmd.Args[0] != "cmd" {
			t.Errorf("windows: argv[0] = %q, want cmd", cmd.Args[0])
		}
		if !strings.Contains(strings.Join(cmd.Args, " "), "codex exec --skip-git-repo-check helmx") {
			t.Errorf("windows: command does not invoke codex: %v", cmd.Args)
		}
		return
	}
	if cmd.Args[0] != "codex" {
		t.Errorf("unix: argv[0] = %q, want codex", cmd.Args[0])
	}
	got := strings.Join(cmd.Args[1:], " ")
	if got != "exec --skip-git-repo-check helmx" {
		t.Errorf("unix: args = %q", got)
	}
}

func TestAvailableDoesNotPanic(t *testing.T) {
	_ = Available()
}
