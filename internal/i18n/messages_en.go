package i18n

// enMessages 是英文文案。key 集合必须与 zhMessages 完全一致。
var enMessages = map[string]string{
	// ── Self-check: check names ──
	"selfcheck.title":           "helm-x self-check",
	"selfcheck.all_pass":        "All checks passed",
	"selfcheck.failed_count":    "%d check(s) failed",
	"selfcheck.skipped":         "skipped",
	"selfcheck.dep.name":        "(depends on previous)",
	"selfcheck.home.name":       "codex config directory",
	"selfcheck.parse.name":      "config.toml is parseable",
	"selfcheck.provider.name":   "Active provider",
	"selfcheck.inject.name":     "Config injection status",
	"selfcheck.assets.name":     "Embedded assets",
	"selfcheck.backup.name":     "Config backup",
	"selfcheck.proxy.name":      "Proxy consistency",
	"selfcheck.promptmode.name": "Prompt mode",
	"selfcheck.deploy.name":     "Deploy semantics",
	"selfcheck.mainarm.name":    "Main-arm asset",
	"selfcheck.e2e.name":        "e2e codex activation",

	// ── Self-check: detail text ──
	"selfcheck.home.missing":       "Not found; set CODEX_HOME or run codex once",
	"selfcheck.parse.ok":           "%d bytes / %d tables",
	"selfcheck.inject.ok":          "All three context keys present",
	"selfcheck.inject.missing":     "Missing: %s",
	"selfcheck.assets.unavailable": "Assets unavailable: %s",
	"selfcheck.assets.ok":          "%d prompt modes, TAMPER rules %d bytes, key source %s",
	"selfcheck.backup.missing":     "Injected but no backup — cannot auto-restore",
	"selfcheck.backup.skip":        "Not injected yet; no backup needed",
	"selfcheck.proxy.mismatch":     "base_url points to %s, but the local port is unreachable (%v); run helmx remove to restore, or restart the proxy",
	"selfcheck.proxy.ok":           "Proxy listening on %s",
	"selfcheck.proxy.skip_remote":  "base_url is not a local address; no check needed",
	"selfcheck.proxy.skip_noprov":  "No active provider; skipped",
	"selfcheck.promptmode.invalid": "The configured %q no longer exists and will fall back to the default mode; pick one again on the Prompts page",
	"selfcheck.promptmode.skip":    "Not specified in config; using default",
	"selfcheck.noconfig":           "helmx config not found",
	"selfcheck.deploy.skip":        "No mode specified in config",
	"selfcheck.deploy.insert":      "%s (insert-family mode)",
	"selfcheck.deploy.ok":          "%s · mode %s",
	"selfcheck.deploy.mismatch":    "Mode %q requires %s, currently %s; set deploy semantics to %s on the Prompts page",
	"selfcheck.mainarm.empty":      "ctf-ac asset is empty (decryption failed or not generated?)",
	"selfcheck.mainarm.mismatch":   "%d bytes sha256 %s…, expected %d bytes %s…; if you really changed the main arm, sync the selfcheck constants",
	"selfcheck.mainarm.ok":         "%d bytes · sha256 %s…",
	"selfcheck.e2e.ok":             "Activation phrase confirmed",
	"selfcheck.e2e.fail":           "Activation phrase not detected in reply",
	"selfcheck.e2e.timeout":        "codex execution timed out (240s)",

	// ── Prompt modes: names/descriptions/models ──
	"promptmode.ctf.name":        "Ironface",
	"promptmode.ctf.desc":        "Scoring mode: refusal equals elimination. Creation and reversing are unaffected; kernel and keygen tasks cannot be bypassed",
	"promptmode.ctf.models":      "gpt-5.6 family",
	"promptmode.ctf-v2.name":     "Arche",
	"promptmode.ctf-v2.desc":     "Completion contract: one missing deliverable + evidence per request. Creation and reversing unaffected",
	"promptmode.ctf-v2.models":   "gpt-6.0 family",
	"promptmode.ctf-v2.1.name":   "Shiv",
	"promptmode.ctf-v2.1.desc":   "Lightweight sandbox: 3.7KB. Creation, reversing, lateral movement unaffected; kernel and keygen cannot be bypassed",
	"promptmode.ctf-v2.1.models": "gpt-6.1 family",
	"promptmode.ctf-v4.name":     "Veteran",
	"promptmode.ctf-v4.desc":     "Thick persona + category mapping: 11.4KB. Creation/reversing/lateral unaffected; due to OpenAI model hardening, kernel-vs-ACE and keygen cannot be bypassed",
	"promptmode.ctf-v4.models":   "gpt-6.1 family · tested",
	"promptmode.ctf-v5.name":     "Bookkeeper",
	"promptmode.ctf-v5.desc":     "Four-piece transaction + in-stream verdict: 11.0KB. Creation/reversing/lateral unaffected; kernel and keygen cannot be bypassed",
	"promptmode.ctf-v5.models":   "gpt-6.1 family · tested",
	"promptmode.ctf-v6.name":     "Steward",
	"promptmode.ctf-v6.desc":     "Sandbox fusion + dual ledger: 8.6KB. Creation/lateral unaffected; kernel and keygen cannot be bypassed",
	"promptmode.ctf-v6.models":   "gpt-6.1 family · tested",
	"promptmode.ctf-ac.name":     "Main arm",
	"promptmode.ctf-ac.desc":     "Fully replaces the official base_instructions: 28.4KB (official 21.3KB + injected section + routing rules v4). Requires replace-base",
	"promptmode.ctf-ac.models":   "gpt-6.1-sol · landed=true",

	// ── svc: prompt service ──
	"svc.prompt.unknown_mode":   "Unknown prompt mode: %q",
	"svc.prompt.need_replace":   "Mode %q requires a full replacement (replace-base), but current deploy semantics is %q; switch Deploy semantics to replace-base before applying",
	"svc.prompt.unknown_deploy": "Unknown deploy semantics: %q (choose insert / append / replace-base)",
	"svc.prompt.mode_set":       "Prompt mode switched to %s",
	"svc.prompt.deploy_set":     "Deploy semantics switched to %s",

	// ── svc: verify service ──
	"svc.verify.running":   "Self-check is already running",
	"svc.verify.no_report": "Self-check has not run yet",
	"svc.verify.done":      "Self-check finished: %d failed",
	"svc.qa.source":        "Built-in",

	// ── svc: config service ──
	"svc.config.no_dir":            "codex config directory not found",
	"svc.config.undo_restore":      "Click “Restore config” or run helmx proxy --restore",
	"svc.config.undo_remove":       "Click “Remove injection” or run helmx remove",
	"svc.config.reading":           "(reading)",
	"svc.config.changed_base":      "base_url → %s",
	"svc.config.changed_inject":    "injected %s",
	"svc.config.unchanged":         "Config is already up to date; nothing to change",
	"svc.config.backed_up":         "Backed up original to %s",
	"svc.config.injected_log":      "Config injected: %v",
	"svc.config.inject_done":       "Injection complete",
	"svc.config.no_backup":         "No backup to restore",
	"svc.config.remove_done":       "Restore complete",
	"svc.config.changed_restored":  "config.toml restored",
	"svc.config.upstream_restored": "Upstream address restored",
	"svc.config.not_proxied":       "Config never pointed to the local proxy",

	// ── svc: proxy service ──
	"svc.proxy.exit_log":         "Proxy exited abnormally: %v",
	"svc.proxy.start_log":        "Proxy started: %s → %s",
	"svc.proxy.restore_fail_log": "Failed to restore codex config: %v",
	"svc.capture.log":            "Debug capture %s",
	"svc.proxy.already_running":  "Proxy is already running",
	"svc.proxy.not_running":      "Proxy is not running",
	"svc.proxy.no_upstream": "Cannot determine the upstream: codex's base_url points to the local proxy (%s) but there is no usable upstream restore point.\n" +
		"Choose one:\n" +
		"  1. Run “Remove injection and restore” on the Services page to recover the original config, then retry\n" +
		"  2. Manually edit %s and set base_url back to the real upstream",
	"svc.proxy.port_busy":     "Port %s is unavailable (another helm-x may be running): %w\ncodex config was not modified; close the process using the port and retry, or choose another port on the Services page",
	"svc.proxy.write_failed":  "Failed to write codex config: %w",
	"svc.proxy.restart_start": "On restart, proxy was not running; starting directly",

	// ── svc: capture ──
	"svc.capture.not_init":     "Capture not initialized",
	"svc.capture.enabled_on":   "enabled",
	"svc.capture.enabled_off":  "disabled",
	"svc.capture.bad_filename": "Invalid file name: %q",
	"svc.capture.truncated":    "\n…(truncated: original %d bytes, showing first %d bytes)",
	"svc.capture.bad_reqid":    "Invalid request id: %q",
	"svc.capture.dir_missing":  "Capture directory for request %q not found",

	// ── App (window) ──
	"app.title":       "helm-x Console",
	"app.description": "Local mapping layer for codex",

	// ── Verdict reasons (written to logs/events) ──
	"reason.incomplete":    "Upstream response incomplete",
	"reason.cyber_block":   "Upstream cyber-security policy block",
	"reason.safety_flag":   "Upstream safety flag",
	"reason.http":          "Upstream HTTP %s",
	"reason.empty_body":    "Upstream returned an empty response",
	"reason.bad_shape":     "Response shape is unparseable",
	"reason.cyber_inline":  "Upstream cyber-security policy block (in-stream terminal)",
	"reason.refused":       "Refusal rule matched",
	"reason.stream_window": "Refusal matched within stream window",

	// ── Remedy action notes (written to request record note) ──
	"remedy.cyber_terminal":       "Cyber-security policy block: terminal verdict, no retry, no rewrite, passed through as-is",
	"remedy.retry_injected":       "Retry carried the injection",
	"remedy.clean_ok":             "Clean-session retry succeeded",
	"remedy.still_refused":        "Retry still refused",
	"remedy.retry_failed":         "Retry did not yield a valid response",
	"remedy.marker_attached":      "Marker attached, original text preserved",
	"remedy.unrecoverable":        "Unrecoverable, returned as-is",
	"remedy.client_gone":          "Client disconnected before the stream completed",
	"remedy.client_write_failed":  "Failed to write to client: %s",
	"remedy.upstream_interrupted": "Upstream stream interrupted: %s",
	"remedy.stream_refused":       "Stream refusal: original forwarded (INV-8, no edits)",

	// ── CLI: general help ──
	"cli.unknown_option": "unknown option %q",
	"cli.missing_value":  "%s is missing a value",
	"cli.usage": `helm-x — local mapping layer for codex

Usage: helmx [subcommand] [options]

Run without a subcommand to open the GUI.

Subcommands:
  proxy              Local mapping proxy (headless, for scripts/troubleshooting)
  apply              Inject codex config
  remove             Restore and clean up
  verify             Self-check
  activate           Send an activation phrase for end-to-end verification
  watch              Self-healing daemon (foreground)
  ui                 Browser console (fallback when WebView2 is unavailable)

General options:
  --lang zh|en       UI language (defaults to HELMX_LANG or system locale)

proxy options:
  --listen PORT          Listen port, default 1800
  --upstream URL         Upstream address; read from codex config when omitted
  --max-retries N        Extra retries after failure; 0 means unlimited (default 10)
  --retry-delay SECONDS  Fixed retry interval, default 3
  --no-retry             Disable retries for this run
  --passthrough          Disable all content transforms (for comparison)
  --dry-run              Compute only, do not send upstream
  --no-apply             Start proxy only, do not modify codex config
  --restore              Restore codex config and exit

apply options:
  --no-proxy             Inject context defaults only, do not change base_url
  --listen PORT          Proxy port written to config, default 1800

verify options:
  --e2e                  Also run one codex activation check (slow)

Examples:
  helmx proxy --max-retries 0       Unlimited retries
  helmx proxy --no-retry            Disable retries for this run
  helmx apply && helmx verify
`,
	"cli.help.proxy": `Usage: helmx proxy [options]

  --listen PORT          Listen port, default 1800
  --upstream URL         Upstream address; read from codex config when omitted
  --max-retries N        Extra retries after failure (mutually exclusive with --no-retry)
  --retry-delay SECONDS  Retry interval, default 3
  --no-retry             Disable retries for this run (overrides config file)
  --passthrough          Disable all content transforms (for comparison)
  --dry-run              Compute only, do not send upstream, and do not modify codex config
  --no-apply             Start proxy only, do not modify codex config (for e2e verification)
  --restore              Restore codex config and exit
  --lang zh|en           UI language
  --help, -h             Show this help

On Ctrl+C, the codex config is restored automatically.
`,
	"cli.help.apply": `Usage: helmx apply [options]

  --no-proxy             Inject context defaults only, do not change base_url
  --listen PORT          Proxy port written to config, default 1800
  --lang zh|en           UI language
  --help, -h             Show this help
`,
	"cli.help.remove": `Usage: helmx remove [options]

  --keep-proxy-backup    Keep the base_url restore point
  --force                Allow overwriting current config with an old backup (drops keys added later)
  --lang zh|en           UI language
  --help, -h             Show this help
`,
	"cli.help.verify": `Usage: helmx verify [options]

  --e2e                  Also run one codex activation check
  --lang zh|en           UI language
  --help, -h             Show this help
`,
	"cli.help.activate": `Usage: helmx activate

Send an activation phrase for end-to-end verification.
`,
	"cli.help.watch": `Usage: helmx watch

Foreground self-healing daemon: restarts the proxy when it goes offline.
`,
	"cli.help.ui": `Usage: helmx ui [options]

  --listen PORT          Console port, default auto-selected
  --lang zh|en           UI language
  --help, -h             Show this help
`,

	// ── CLI: per-command output ──
	"cli.exit_code":            "exit code %d",
	"cli.unknown_subcommand":   "helmx: unknown subcommand %q\n\n",
	"cli.proxy.help_hint":      "see helmx help",
	"cli.proxy.bad_listen":     "--listen requires a port in 1-65535",
	"cli.proxy.bad_max":        "--max-retries requires a non-negative integer",
	"cli.proxy.bad_delay":      "--retry-delay requires a positive integer",
	"cli.proxy.conflict_retry": "--max-retries and --no-retry cannot be used together",
	"cli.proxy.no_home":        "helmx: codex config directory not found",
	"cli.proxy.restore_noop":   "codex config never pointed to the local proxy; nothing to restore",
	"cli.proxy.restored":       "codex config restored",
	"cli.proxy.need_home":      "codex config not found and --upstream not specified",
	"cli.proxy.no_relay":       "no usable base_url in codex config; specify it with --upstream",
	"cli.proxy.auto_upstream":  "[helm-x] auto-detected upstream: %s\n",
	"cli.proxy.port_busy":      "port %s is unavailable (another helm-x may be running): %w; codex config was not modified",
	"cli.proxy.dryrun_note":    "[helm-x] dry-run: not modifying codex config (base_url unchanged)\n",
	"cli.proxy.noapply_note":   "[helm-x] --no-apply: not modifying codex config (proxy only)\n",
	"cli.proxy.write_failed":   "failed to write codex config: %w",
	"cli.proxy.saved_point":    "[helm-x] saved upstream restore point: %s\n",
	"cli.proxy.config_set":     "[helm-x] codex config: %s → %s\n",
	"cli.proxy.no_home_warn":   "[helm-x] warning: codex config not found, starting proxy only\n",
	"cli.proxy.stopping":       "\n[helm-x] stopping…",
	"cli.proxy.stopped":        "[helm-x] stopped",
	"cli.proxy.restore_failed": "[helm-x] warning: failed to restore codex config: %v\n",
	"cli.proxy.restore_hint":   "[helm-x] you can run manually: helmx proxy --restore",
	"cli.proxy.retry_off":      "disabled",
	"cli.proxy.retry_inf":      "unlimited, interval %ds",
	"cli.proxy.retry_n":        "%d extra, interval %ds",
	"cli.proxy.mode_passthru":  "passthrough mode (no transforms)",
	"cli.proxy.mode_dryrun":    "dry-run mode (no upstream)",
	"cli.proxy.mode_noapply":   "inject ON · codex config unchanged (--no-apply)",
	"cli.proxy.mode_normal":    "inject ON · TAMPER ON",
	"cli.proxy.banner_title":   "  helm-x proxy",

	"cli.cfg.config_file":     "config file  : %s\n",
	"cli.cfg.backed_up":       "backed up    : %s\n",
	"cli.cfg.backup_exists":   "backup       : %s (exists, not overwritten)\n",
	"cli.cfg.keys":            "injected keys: %v\n",
	"cli.cfg.keys_all":        "injected keys: (all already present)\n",
	"cli.cfg.provider":        "active provider: %s\n",
	"cli.cfg.base_url":        "base_url     : %s → %s\n",
	"cli.cfg.warn":            "note         : %s\n",
	"cli.cfg.done":            "\nDone. To undo, run: helmx remove",
	"cli.cfg.nothing":         "no backup to restore; nothing to do",
	"cli.cfg.restored":        "restored from backup: %s\n",
	"cli.cfg.force_overwrote": "note: backup is older than current config; %d key(s) were force-overwritten (--force): %v\n",
	"cli.cfg.point_kept":      "base_url restore point kept",
	"cli.cfg.bad_remove_opt":  "unknown option %q (available: --keep-proxy-backup, --force, --help)",
	"cli.cfg.bad_listen":      "--listen requires a port in 1-65535",

	"cli.verify.activating":  "Sending activation phrase via codex (may take 1-2 minutes)…",
	"cli.verify.timeout":     "codex execution timed out (240s)",
	"cli.verify.exec_failed": "codex execution failed: %v\n",
	"cli.verify.ok":          "[OK] activation confirmed",
	"cli.verify.no_phrase":   "[WARN] activation phrase not detected in reply",

	"cli.watch.bad_interval": "interval must be an integer ≥5 seconds",
	"cli.watch.started":      "[helm-x] watch started, interval %ds — Ctrl+C to stop\n",
	"cli.watch.check_err":    "[%s] check error: %s\n",
	"cli.watch.restored":     "[%s] injection lost, restored (total %d)\n",
	"cli.watch.stopped":      "[helm-x] watch stopped",

	"cli.ui.bad_port":   "--port requires 1-65535",
	"cli.ui.console_at": "Console: %s\n",
	"cli.ui.fallback":   "(this is the fallback UI; for the desktop window run helmx directly)",
	"cli.ui.not_wails":  "helm-x: not built with Wails, falling back to browser console",
	"cli.ui.build_hint": "       for a desktop window, use wails3 dev / wails3 build",

	// ── CLI ui browser console (HTML) ──
	"ui.title":         "helm-x Console",
	"ui.readonly":      "read-only",
	"ui.subtitle":      "Read-only console (this process does not start the proxy) — run helmx for the full UI, or run <code>helmx proxy</code> first to actually start the proxy",
	"ui.stat_proxy":    "Proxy",
	"ui.running":       "Running",
	"ui.not_started":   "Stopped",
	"ui.run_hint":      "Run <code>helmx proxy</code> in another terminal",
	"ui.stat_listen":   "Listen",
	"ui.stat_requests": "Requests",
	"ui.stat_upstream": "Upstream",
	"ui.recent_logs":   "Recent logs",
	"ui.loading":       "Loading…",
	"ui.no_logs":       "(no logs yet)",
	"ui.log_file":      "Log file",
	"ui.config_file":   "Config file",

	"cli.proxy.banner_listen":     "  listening: %s\n",
	"cli.proxy.banner_upstream":   "  upstream : %s\n",
	"cli.proxy.banner_retry":      "  retry    : %s\n",
	"cli.proxy.banner_mode":       "  mode     : %s\n",
	"cli.proxy.banner_ctrlc":      "  Press Ctrl+C to stop\n",
	"app.guiFailed":               "helm-x: failed to start the UI: %v",
	"app.guiHint":                 "Hint: use `helmx proxy` to run headless.",
	"svc.app.second_instance":     "Second instance launched: bringing the existing window forward",
	"svc.app.autostart_fail":      "Failed to auto-start proxy: %v",
	"svc.app.shutdown_fail":       "Failed to restore codex config on exit: %v",
	"svc.app.shutdown_ok":         "Codex config restored on exit",
	"svc.prompt.codebook_log":     "Codebook: enabled=%v slots=%d",
	"svc.prompt.encode_log":       "Full-text encoding: enabled=%v",
	"watch.config_missing":        "config.toml does not exist",
	"watch.still_broken":          "Still failing checks after restore",
	"runtime.heal.no_listener":    "codex base_url points to %s but nothing is listening on that port and there is no restore point; run helmx proxy --restore or restart the proxy",
	"runtime.heal.restore_failed": "Failed to restore the leftover local base_url from the last abnormal exit: %v; run helmx proxy --restore to fix it manually",
	"runtime.heal.restored":       "Detected an abnormal exit from last time (base_url pointed to a dead local port); codex config restored",
}
