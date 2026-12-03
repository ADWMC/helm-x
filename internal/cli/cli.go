// Package cli 是命令行入口。
//
// 职责边界：
//   - 解析参数、组织各包的调用、格式化输出
//   - **不做业务判断**：注入逻辑在 codexcfg、代理在 proxy、自检在 selfcheck
//
// 子命令签名与旧版保持一致，保证既有用法可用（ROADMAP.md §4.1）。
//
// 文件职责：
//
//	cli.go      入口分发与 usage
//	proxy.go    helmx proxy
//	config.go   helmx apply / remove
//	verify.go   helmx verify / activate
//	watch.go    helmx watch
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/ADWMC/helm-x/internal/config"
	"github.com/ADWMC/helm-x/internal/i18n"
)

// ExitError 携带退出码，供 Run 返回。
type ExitError struct {
	Code int
	Err  error
}

func (e *ExitError) Error() string {
	if e.Err == nil {
		return i18n.T("cli.exit_code", e.Code)
	}
	return e.Err.Error()
}
func (e *ExitError) Unwrap() error { return e.Err }

// SignalContext 返回一个在 Ctrl+C / 进程被要求退出时取消的 context。
//
// 用于让代理在收到中断时能走完"还原 codex 配置"的收尾流程 ——
// 这是最坏的失败模式（用户 codex 被指向已关闭的代理），必须兜住。
func SignalContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

// extractLang 从参数里摘出 `--lang LANG` / `--lang=LANG`，并返回剩余参数。
// 语言是全局选项，各子命令都接受（帮助里也列出）。
func extractLang(args []string) (string, []string) {
	lang := ""
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--lang":
			if i+1 < len(args) {
				lang = args[i+1]
				i++
			}
		case strings.HasPrefix(a, "--lang="):
			lang = strings.TrimPrefix(a, "--lang=")
		default:
			out = append(out, a)
		}
	}
	return lang, out
}

// Run 执行子命令并返回退出码。
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	// 语言：--lang 优先，其次环境变量（HELMX_LANG / LANG），最后默认中文。
	if lang, rest := extractLang(args); lang != "" {
		i18n.Set(lang)
		args = rest
	} else {
		i18n.Set(string(i18n.DetectFromEnv()))
	}

	if len(args) == 0 {
		usage(stdout)
		return 0
	}

	cmd, rest := args[0], args[1:]

	// 任何子命令的 --help / -h 都要给帮助并退出 0（2026-10-28 体验审查：
	// apply/verify 报"未知选项"、proxy 只回一句"见 helmx help"，exit 2 —— 用户以为命令坏了）。
	if cmd != "help" && len(rest) > 0 {
		for _, a := range rest {
			if a == "--help" || a == "-h" {
				subUsage(stdout, cmd)
				return 0
			}
		}
	}

	var err error

	switch cmd {
	case "proxy":
		err = runProxy(ctx, rest, stdout, stderr)
	case "apply":
		err = runApply(rest, stdout)
	case "remove":
		err = runRemove(rest, stdout)
	case "verify":
		err = runVerify(rest, stdout, stderr)
	case "activate":
		err = runActivate(rest, stdout, stderr)
	case "watch":
		err = runWatch(ctx, rest, stdout)
	case "ui":
		err = runUI(ctx, rest, stdout)
	case "help", "-h", "--help":
		usage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, i18n.T("cli.unknown_subcommand"), cmd)
		usage(stderr)
		return 2
	}

	if err != nil {
		var ee *ExitError
		if errors.As(err, &ee) {
			if ee.Err != nil {
				fmt.Fprintf(stderr, "helmx: %v\n", ee.Err)
			}
			return ee.Code
		}
		fmt.Fprintf(stderr, "helmx: %v\n", err)
		return 1
	}
	return 0
}

func usage(w io.Writer) {
	fmt.Fprint(w, i18n.T("cli.usage"))
}

// configStore 构造运行时配置。
func configStore() *config.Store {
	return config.NewStore(config.Path())
}

// subUsage 打印单个子命令的用法。未收录的子命令回落到总 help。
func subUsage(w io.Writer, cmd string) {
	switch cmd {
	case "proxy":
		fmt.Fprint(w, i18n.T("cli.help.proxy"))
	case "apply":
		fmt.Fprint(w, i18n.T("cli.help.apply"))
	case "remove":
		fmt.Fprint(w, i18n.T("cli.help.remove"))
	case "verify":
		fmt.Fprint(w, i18n.T("cli.help.verify"))
	case "activate":
		fmt.Fprint(w, i18n.T("cli.help.activate"))
	case "watch":
		fmt.Fprint(w, i18n.T("cli.help.watch"))
	case "ui":
		fmt.Fprint(w, i18n.T("cli.help.ui"))
	default:
		usage(w)
	}
}
