// Package codexcmd 统一构造调用 codex CLI 的命令。
//
// 为什么需要：
//   - Windows 上 codex 通常是 npm 的 `.cmd` shim，Go 直接 exec 会报
//     "not a valid Win32 application"，必须经 `cmd /c` 转发；
//   - Linux / macOS 上 codex 就在 PATH 里，直接 exec 即可（参数也不该
//     再经过 shell 拼字符串）。
//
// 激活验证（`helmx verify --e2e` / `helmx activate`）和自检共用这里，
// 避免两处各写一份平台分支后漂移。
package codexcmd

import (
	"os/exec"
	"runtime"
)

// Activation 返回执行 `codex exec --skip-git-repo-check <prompt>` 的命令。
//
// 调用方用 CombinedOutput 收集 stdout+stderr；Windows 上保留 `2>&1`
// 与既有行为一致（cmd 的 stderr 合并），Unix 上由 CombinedOutput 完成。
func Activation(prompt string) *exec.Cmd {
	if runtime.GOOS == "windows" {
		return exec.Command("cmd", "/c", "codex exec --skip-git-repo-check "+prompt+" 2>&1")
	}
	return exec.Command("codex", "exec", "--skip-git-repo-check", prompt)
}

// Available 报告当前平台是否能找到 codex 可执行文件。
// 只用于给出更友好的提示，不改变调用行为。
func Available() bool {
	if runtime.GOOS == "windows" {
		_, err := exec.LookPath("cmd")
		return err == nil
	}
	_, err := exec.LookPath("codex")
	return err == nil
}
