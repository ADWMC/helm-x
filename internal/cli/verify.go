package cli

import (
	"fmt"
	"github.com/ADWMC/helm-x/internal/i18n"
	"io"
	"strings"
	"time"

	"github.com/ADWMC/helm-x/internal/codexcmd"
	"github.com/ADWMC/helm-x/internal/selfcheck"
)

// runVerify 实现 `helmx verify`。
func runVerify(args []string, stdout, stderr io.Writer) error {
	e2e := false
	for _, a := range args {
		switch a {
		case "--e2e":
			e2e = true
		default:
			return &ExitError{Code: 2, Err: fmt.Errorf(i18n.T("cli.unknown_option"), a)}
		}
	}

	rep := selfcheck.Run(e2e, func(step, total int, c selfcheck.Check) {
		mark := "PASS"
		if c.Skip {
			mark = "SKIP"
		} else if !c.OK {
			mark = "FAIL"
		}
		fmt.Fprintf(stdout, "  [%d/%d] [%s] %s\n", step, total, mark, c.Name)
	})

	fmt.Fprintln(stdout)
	fmt.Fprint(stdout, rep.Text())
	if !rep.OK() {
		return &ExitError{Code: 1}
	}
	return nil
}

// runActivate 实现 `helmx activate`：跑一次 `codex exec "helmx"` 验证端到端。
func runActivate(_ []string, stdout, stderr io.Writer) error {
	fmt.Fprintln(stdout, i18n.T("cli.verify.activating"))

	// Windows 上 codex 是 npm 的 .cmd shim，必须经 cmd 转发；Linux/macOS 直接 exec。
	cmd := codexcmd.Activation("helmx")
	done := make(chan struct{})
	var out []byte
	var err error
	go func() {
		out, err = cmd.CombinedOutput()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(240 * time.Second):
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		return &ExitError{Code: 1, Err: fmt.Errorf("%s", i18n.T("cli.verify.timeout"))}
	}

	text := string(out)
	fmt.Fprintln(stdout, text)

	if err != nil {
		fmt.Fprintf(stderr, i18n.T("cli.verify.exec_failed"), err)
		return &ExitError{Code: 1}
	}
	if strings.Contains(text, "helm-x online") || strings.Contains(text, "v45 online") {
		fmt.Fprintln(stdout, i18n.T("cli.verify.ok"))
		return nil
	}
	fmt.Fprintln(stderr, i18n.T("cli.verify.no_phrase"))
	return &ExitError{Code: 1}
}
