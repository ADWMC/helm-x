package cli

import (
	"fmt"
	"github.com/ADWMC/helm-x/internal/i18n"
	"io"
	"strconv"

	"github.com/ADWMC/helm-x/internal/codexcfg"
)

// runApply 实现 `helmx apply`：注入 codex 配置。
func runApply(args []string, stdout io.Writer) error {
	noProxy := false
	port := 1800

	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "--no-proxy":
			noProxy = true
		case "--listen":
			v, err := nextArg(args, &i, "--listen")
			if err != nil {
				return &ExitError{Code: 2, Err: err}
			}
			p, cerr := strconv.Atoi(v)
			if cerr != nil || p <= 0 || p > 65535 {
				return &ExitError{Code: 2, Err: fmt.Errorf("%s", i18n.T("cli.cfg.bad_listen"))}
			}
			port = p
		default:
			return &ExitError{Code: 2, Err: fmt.Errorf(i18n.T("cli.unknown_option"), a)}
		}
	}

	home, err := codexcfg.Find()
	if err != nil {
		return err
	}

	opts := codexcfg.ApplyOptions{}
	if !noProxy {
		opts.ProxyAddr = fmt.Sprintf("http://127.0.0.1:%d/v1", port)
	}

	res, err := home.Apply(opts)
	if err != nil {
		return err
	}

	fmt.Fprintf(stdout, i18n.T("cli.cfg.config_file"), res.ConfigPath)
	if res.BackupMade {
		fmt.Fprintf(stdout, i18n.T("cli.cfg.backed_up"), res.BackupPath)
	} else {
		fmt.Fprintf(stdout, i18n.T("cli.cfg.backup_exists"), res.BackupPath)
	}
	if len(res.InjectedKey) > 0 {
		fmt.Fprintf(stdout, i18n.T("cli.cfg.keys"), res.InjectedKey)
	} else {
		fmt.Fprint(stdout, i18n.T("cli.cfg.keys_all"))
	}
	if res.Provider != "" {
		fmt.Fprintf(stdout, i18n.T("cli.cfg.provider"), res.Provider)
	}
	if res.NewBaseURL != "" {
		fmt.Fprintf(stdout, i18n.T("cli.cfg.base_url"), res.OldBaseURL, res.NewBaseURL)
	}
	for _, w := range res.Warnings {
		fmt.Fprintf(stdout, i18n.T("cli.cfg.warn"), w)
	}
	fmt.Fprintln(stdout, i18n.T("cli.cfg.done"))
	return nil
}

// runRemove 实现 `helmx remove`：逐字节还原并清理。
func runRemove(args []string, stdout io.Writer) error {
	keep := false
	force := false
	for _, a := range args {
		switch a {
		case "--keep-proxy-backup":
			keep = true
		case "--force":
			force = true
		default:
			return &ExitError{Code: 2, Err: fmt.Errorf(i18n.T("cli.cfg.bad_remove_opt"), a)}
		}
	}

	home, err := codexcfg.Find()
	if err != nil {
		return err
	}

	res, err := home.Remove(codexcfg.RemoveOptions{KeepProxyBackup: keep, Force: force})
	if err != nil {
		return err
	}
	if res.NothingToDo {
		fmt.Fprintln(stdout, i18n.T("cli.cfg.nothing"))
		return nil
	}
	fmt.Fprintf(stdout, i18n.T("cli.cfg.restored"), res.ConfigPath)
	if len(res.ExtraKeys) > 0 {
		fmt.Fprintf(stdout, i18n.T("cli.cfg.force_overwrote"),
			len(res.ExtraKeys), res.ExtraKeys)
	}
	if res.ProxyBakKept {
		fmt.Fprintln(stdout, i18n.T("cli.cfg.point_kept"))
	}
	return nil
}
