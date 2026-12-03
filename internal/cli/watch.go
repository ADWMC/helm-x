package cli

import (
	"context"
	"fmt"
	"github.com/ADWMC/helm-x/internal/i18n"
	"io"
	"strconv"
	"time"

	"github.com/ADWMC/helm-x/internal/codexcfg"
	"github.com/ADWMC/helm-x/internal/watch"
)

// runWatch 实现 `helmx watch`：前台自愈守护。
//
// 周期检查注入状态，被改坏就恢复。与旧版 watch 行为一致。
func runWatch(ctx context.Context, args []string, stdout io.Writer) error {
	interval := 60
	if len(args) > 0 {
		n, err := strconv.Atoi(args[0])
		if err != nil || n < 5 {
			return &ExitError{Code: 2, Err: fmt.Errorf("%s", i18n.T("cli.watch.bad_interval"))}
		}
		interval = n
	}

	home, err := codexcfg.Find()
	if err != nil {
		return err
	}

	w := watch.New(home, interval)
	fmt.Fprintf(stdout, i18n.T("cli.watch.started"), interval)

	w.RunForeground(ctx.Done(), func(st watch.Status) {
		ts := time.Now().Format("15:04:05")
		switch {
		case st.LastError != "":
			fmt.Fprintf(stdout, i18n.T("cli.watch.check_err"), ts, st.LastError)
		case st.Restores > 0 && !st.LastRestore.IsZero() && time.Since(st.LastRestore) < time.Duration(interval)*time.Second:
			fmt.Fprintf(stdout, i18n.T("cli.watch.restored"), ts, st.Restores)
		}
	})

	fmt.Fprintln(stdout, i18n.T("cli.watch.stopped"))
	return nil
}
