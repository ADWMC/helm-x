package cli

import (
	"context"
	"fmt"
	"github.com/ADWMC/helm-x/internal/i18n"
	"io"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/ADWMC/helm-x/internal/codexcfg"
	"github.com/ADWMC/helm-x/internal/proxy"
	"github.com/ADWMC/helm-x/internal/runtime"
)

// runProxy 实现 `helmx proxy`。
//
// 启动流程（与旧版一致）：
//  1. 确定上游（--upstream 或从 codex 配置自动读）
//  2. 把 codex 的 base_url 指向本代理
//  3. 起服务，阻塞直到中断
//  4. **收尾时还原 codex 配置** —— 这是最坏的失败模式，必须兜住
func runProxy(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	opts, err := parseProxyArgs(args)
	if err != nil {
		return &ExitError{Code: 2, Err: err}
	}

	rt := newRuntime(stdout)
	defer rt.Close()

	home, hasHome := rt.Home()

	if opts.restore {
		if !hasHome {
			fmt.Fprintln(stdout, i18n.T("cli.proxy.no_home"))
			return &ExitError{Code: 1}
		}
		done, rerr := home.RestoreProxyOn(opts.listen)
		if rerr != nil {
			return rerr
		}
		if !done {
			fmt.Fprintln(stdout, i18n.T("cli.proxy.restore_noop"))
			return nil
		}
		fmt.Fprintln(stdout, i18n.T("cli.proxy.restored"))
		return nil
	}

	// 1. 确定上游
	upstream := opts.upstream
	if upstream == "" {
		if !hasHome {
			return &ExitError{Code: 2, Err: fmt.Errorf("%s", i18n.T("cli.proxy.need_home"))}
		}
		relay, rerr := home.RelayURLFor(opts.listen)
		if rerr != nil || relay == "" {
			return &ExitError{Code: 2, Err: fmt.Errorf("%s", i18n.T("cli.proxy.no_relay"))}
		}
		upstream = relay
		fmt.Fprintf(stdout, i18n.T("cli.proxy.auto_upstream"), relay)
	}

	// 2. 先绑定端口 —— 失败时不动用户的 codex 配置
	addr := fmt.Sprintf("127.0.0.1:%d", opts.listen)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return &ExitError{Code: 2, Err: fmt.Errorf(
			i18n.T("cli.proxy.port_busy"), addr, err)}
	}

	// 3. 把 codex 指向本代理
	//
	// --dry-run 承诺"只计算不发上游"，但它同样会改写用户的 codex 配置 ——
	// 实测强杀后 base_url 停在死端口（2026-10-28 体验审查）。干跑不该产生副作用。
	proxyURL := "http://" + addr + "/v1"
	applied := hasHome && !opts.dryRun && !opts.noApply
	if hasHome && opts.dryRun {
		fmt.Fprint(stdout, i18n.T("cli.proxy.dryrun_note"))
	} else if hasHome && opts.noApply {
		fmt.Fprint(stdout, i18n.T("cli.proxy.noapply_note"))
	} else if hasHome {
		res, aerr := home.Apply(codexcfg.ApplyOptions{ProxyAddr: proxyURL})
		if aerr != nil {
			_ = ln.Close()
			return fmt.Errorf(i18n.T("cli.proxy.write_failed"), aerr)
		}
		if res.ProxyBak != "" {
			fmt.Fprintf(stdout, i18n.T("cli.proxy.saved_point"), res.ProxyBak)
		}
		fmt.Fprintf(stdout, i18n.T("cli.proxy.config_set"), res.Provider, proxyURL)
	} else {
		fmt.Fprint(stdout, i18n.T("cli.proxy.no_home_warn"))
	}

	// 重试策略：只要用户显式敲了相关 flag，就以 flag 为准（不被配置文件覆盖）。
	var retryOverride *proxy.RetryOptions
	if opts.maxSet || opts.delaySet || opts.noRetrySet {
		r := opts.retry
		retryOverride = &r
	}

	// 4. 起服务
	engine, err := rt.StartProxy(ctx, proxy.Options{
		Listener:      ln,
		Listen:        addr,
		Upstream:      upstream,
		InjectTail:    rt.Store.Get().InjectTail,
		Passthrough:   opts.passthrough,
		DryRun:        opts.dryRun,
		Retry:         opts.retry,
		RetryOverride: retryOverride,
		Events:        rt.Sink(),
	})
	if err != nil {
		if applied {
			_, _ = home.RestoreProxyOn(opts.listen)
		}
		_ = ln.Close()
		return err
	}

	printProxyBanner(stdout, engine, opts)

	// 收到中断后先把配置还原，再退出
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, 1)
	go func() { errCh <- engine.Start(runCtx) }()

	select {
	case <-ctx.Done():
		fmt.Fprintln(stdout, i18n.T("cli.proxy.stopping"))
	case err := <-errCh:
		if applied {
			restoreHome(rt, opts.listen, stdout)
		}
		return err
	}

	cancel()
	select {
	case <-errCh:
	case <-time.After(5 * time.Second):
	}
	if applied {
		restoreHome(rt, opts.listen, stdout)
	}
	fmt.Fprintln(stdout, i18n.T("cli.proxy.stopped"))
	return nil
}

// restoreHome 还原 codex 的 base_url。
//
// 三重兜底思路（旧版也是三重，proxy.cpp:1412-1417）：
// 信号处理 → 正常退出 → 手动 --restore。
func restoreHome(rt *runtime.Runtime, listenPort int, stdout io.Writer) {
	home, ok := rt.Home()
	if !ok {
		return
	}
	done, err := home.RestoreProxyOn(listenPort)
	switch {
	case err != nil:
		fmt.Fprintf(stdout, i18n.T("cli.proxy.restore_failed"), err)
		fmt.Fprintln(stdout, i18n.T("cli.proxy.restore_hint"))
	case done:
		fmt.Fprintln(stdout, i18n.T("cli.proxy.restored"))
	}
}

func printProxyBanner(w io.Writer, e *proxy.Engine, o proxyArgs) {
	retry := i18n.T("cli.proxy.retry_off")
	if o.retry.Enabled {
		if o.retry.MaxRetries == 0 {
			retry = fmt.Sprintf(i18n.T("cli.proxy.retry_inf"), o.retry.DelaySeconds)
		} else {
			retry = fmt.Sprintf(i18n.T("cli.proxy.retry_n"), o.retry.MaxRetries, o.retry.DelaySeconds)
		}
	}
	fmt.Fprint(w, "==============================================\n")
	fmt.Fprint(w, i18n.T("cli.proxy.banner_title")+"\n")
	fmt.Fprintf(w, i18n.T("cli.proxy.banner_listen"), e.Addr())
	fmt.Fprintf(w, i18n.T("cli.proxy.banner_upstream"), e.UpstreamURL())
	fmt.Fprintf(w, i18n.T("cli.proxy.banner_retry"), retry)
	mode := i18n.T("cli.proxy.mode_normal")
	if o.passthrough {
		mode = i18n.T("cli.proxy.mode_passthru")
	} else if o.dryRun {
		mode = i18n.T("cli.proxy.mode_dryrun")
	} else if o.noApply {
		mode = i18n.T("cli.proxy.mode_noapply")
	}
	fmt.Fprintf(w, i18n.T("cli.proxy.banner_mode"), mode)
	fmt.Fprint(w, i18n.T("cli.proxy.banner_ctrlc"))
	fmt.Fprint(w, "==============================================\n")
}

type proxyArgs struct {
	listen      int
	upstream    string
	passthrough bool
	dryRun      bool
	// noApply 为真时不改写 codex 配置（只起代理）。
	//
	// 为什么需要（2026-11-22 实测踩到）：`helmx proxy` 默认把 codex 的 base_url
	// 指向本代理，强杀进程会跳过收尾还原，用户的 codex 就停在死端口上。
	// 对着假上游做端到端验证时根本不该碰配置，所以给一个显式的"不接管"开关。
	noApply bool
	// noRetrySet 记录用户是否敲了 --no-retry（与 maxSet/delaySet 一起决定覆盖）
	noRetrySet bool
	restore    bool
	retry      proxy.RetryOptions
	// 以下标记 CLI 是否显式覆盖了配置
	maxSet   bool
	delaySet bool
}

func parseProxyArgs(args []string) (proxyArgs, error) {
	o := proxyArgs{listen: 1800, retry: proxy.DefaultRetryOptions()}
	sawMax, sawNoRetry := false, false

	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "--listen":
			v, err := nextArg(args, &i, "--listen")
			if err != nil {
				return o, err
			}
			p, err := strconv.Atoi(v)
			if err != nil || p <= 0 || p > 65535 {
				return o, fmt.Errorf("%s", i18n.T("cli.proxy.bad_listen"))
			}
			o.listen = p
		case "--upstream":
			v, err := nextArg(args, &i, "--upstream")
			if err != nil {
				return o, err
			}
			o.upstream = strings.TrimSpace(v)
		case "--max-retries":
			v, err := nextArg(args, &i, "--max-retries")
			if err != nil {
				return o, err
			}
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				return o, fmt.Errorf("%s", i18n.T("cli.proxy.bad_max"))
			}
			sawMax = true
			o.maxSet = true
			o.retry.Enabled = true
			o.retry.MaxRetries = n
		case "--retry-delay":
			v, err := nextArg(args, &i, "--retry-delay")
			if err != nil {
				return o, err
			}
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 {
				return o, fmt.Errorf("%s", i18n.T("cli.proxy.bad_delay"))
			}
			o.delaySet = true
			o.retry.DelaySeconds = n
		case "--no-retry":
			sawNoRetry = true
			o.noRetrySet = true
			o.retry.Enabled = false
		case "--passthrough":
			o.passthrough = true
		case "--dry-run":
			o.dryRun = true
		case "--no-apply":
			o.noApply = true
		case "--restore":
			o.restore = true
		case "--help", "-h":
			return o, fmt.Errorf("%s", i18n.T("cli.proxy.help_hint"))
		default:
			return o, fmt.Errorf(i18n.T("cli.unknown_option"), a)
		}
	}

	if sawMax && sawNoRetry {
		return o, fmt.Errorf("%s", i18n.T("cli.proxy.conflict_retry"))
	}
	return o, nil
}

func nextArg(args []string, i *int, name string) (string, error) {
	if *i+1 >= len(args) {
		return "", fmt.Errorf(i18n.T("cli.missing_value"), name)
	}
	*i++
	return args[*i], nil
}
