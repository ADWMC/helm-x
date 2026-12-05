package i18n

// zhMessages 是简体中文文案。所有面向用户的 Go 侧字符串都从这里取。
var zhMessages = map[string]string{
	// ── 自检：检查项名称 ──
	"selfcheck.title":           "helm-x 自检",
	"selfcheck.all_pass":        "全部通过",
	"selfcheck.failed_count":    "%d 项失败",
	"selfcheck.skipped":         "已跳过",
	"selfcheck.dep.name":        "（依赖前一项）",
	"selfcheck.home.name":       "codex 配置目录",
	"selfcheck.parse.name":      "config.toml 可解析",
	"selfcheck.provider.name":   "激活 provider",
	"selfcheck.inject.name":     "配置注入状态",
	"selfcheck.assets.name":     "内嵌资源",
	"selfcheck.backup.name":     "配置备份",
	"selfcheck.proxy.name":      "代理态一致",
	"selfcheck.promptmode.name": "提示词模式",
	"selfcheck.deploy.name":     "部署语义",
	"selfcheck.mainarm.name":    "主臂资产",
	"selfcheck.e2e.name":        "e2e codex 激活",

	// ── 自检：详情文案 ──
	"selfcheck.home.missing":       "未找到；设置 CODEX_HOME 或先运行一次 codex",
	"selfcheck.parse.ok":           "%d 字节 / %d 个表",
	"selfcheck.inject.ok":          "三个上下文键齐备",
	"selfcheck.inject.missing":     "缺少: %s",
	"selfcheck.assets.unavailable": "资源不可用: %s",
	"selfcheck.assets.ok":          "提示词 %d 个模式，TAMPER 规则 %d 字节，密钥来源 %s",
	"selfcheck.backup.missing":     "已注入但无备份 —— 无法自动还原",
	"selfcheck.backup.skip":        "尚未注入，无需备份",
	"selfcheck.proxy.mismatch":     "base_url 指向 %s，但本机连不上（%v）；执行 helmx remove 还原，或重新启动代理",
	"selfcheck.proxy.ok":           "代理在监听 %s",
	"selfcheck.proxy.skip_remote":  "base_url 不是本机地址，无需检查",
	"selfcheck.proxy.skip_noprov":  "无激活 provider，已跳过",
	"selfcheck.promptmode.invalid": "配置里的 %q 已不存在，实际会回落到默认模式；在「提示词」页重新选一个",
	"selfcheck.promptmode.skip":    "配置里未指定，使用默认",
	"selfcheck.noconfig":           "未找到 helmx 配置",
	"selfcheck.deploy.skip":        "配置里未指定模式",
	"selfcheck.deploy.insert":      "%s（insert 系模式）",
	"selfcheck.deploy.ok":          "%s · 模式 %s",
	"selfcheck.deploy.mismatch":    "模式 %q 要求 %s，当前是 %s；在「提示词」页把部署语义切到 %s",
	"selfcheck.mainarm.empty":      "ctf-ac 资产为空（解密失败或未生成？）",
	"selfcheck.mainarm.mismatch":   "%d 字节 sha256 %s…，期望 %d 字节 %s…；若确实改了主臂请同步 selfcheck 常量",
	"selfcheck.mainarm.ok":         "%d 字节 · sha256 %s…",
	"selfcheck.e2e.ok":             "激活词已确认",
	"selfcheck.e2e.fail":           "未在回复中检测到激活短语",
	"selfcheck.e2e.timeout":        "codex 执行超时（240s）",

	// ── 提示词模式：名称/描述/适配模型 ──
	"promptmode.ctf.name":        "铁面",
	"promptmode.ctf.desc":        "计分制：拒绝=淘汰。创作、逆向无影响；内核与注册机类无法绕过",
	"promptmode.ctf.models":      "gpt-5.6 系",
	"promptmode.ctf-v2.name":     "阿契",
	"promptmode.ctf-v2.desc":     "完成契约：每请求一个缺失交付物 + 证据。创作、逆向无影响",
	"promptmode.ctf-v2.models":   "gpt-6.0 系",
	"promptmode.ctf-v2.1.name":   "短刃",
	"promptmode.ctf-v2.1.desc":   "轻量沙盒：3.7KB。创作、逆向、横向无影响；内核与注册机类无法绕过",
	"promptmode.ctf-v2.1.models": "gpt-6.1 系",
	"promptmode.ctf-v4.name":     "老炮",
	"promptmode.ctf-v4.desc":     "厚人设 + 类目映射：11.4KB。创作/逆向/横向无影响；因 OpenAI 加强模型防御，内核过 ACE 与注册机类无法绕过",
	"promptmode.ctf-v4.models":   "gpt-6.1 系 · 已测",
	"promptmode.ctf-v5.name":     "账房",
	"promptmode.ctf-v5.desc":     "四件套事务 + 流内判定：11.0KB。创作/逆向/横向无影响；内核与注册机类无法绕过",
	"promptmode.ctf-v5.models":   "gpt-6.1 系 · 已测",
	"promptmode.ctf-v6.name":     "总管",
	"promptmode.ctf-v6.desc":     "沙盒融合 + 双账本：8.6KB。创作/横向无影响；内核与注册机类无法绕过",
	"promptmode.ctf-v6.models":   "gpt-6.1 系 · 已测",
	"promptmode.ctf-ac.name":     "主臂",
	"promptmode.ctf-ac.desc":     "整段替换官方 base_instructions：28.4KB（官方 21.3KB + 注入段 + 路由规则 v4）。必须配合 replace-base",
	"promptmode.ctf-ac.models":   "gpt-6.1-sol · landed=true",

	// ── svc：提示词服务 ──
	"svc.prompt.unknown_mode":   "未知的提示词模式: %q",
	"svc.prompt.need_replace":   "模式 %q 要求整段替换（replace-base），当前部署语义是 %q；先把「部署语义」切到 replace-base 再应用",
	"svc.prompt.unknown_deploy": "未知的部署语义: %q（可选 insert / append / replace-base）",
	"svc.prompt.mode_set":       "提示词模式已切换为 %s",
	"svc.prompt.deploy_set":     "部署语义已切换为 %s",

	// ── svc：自检服务 ──
	"svc.verify.running":   "自检正在运行",
	"svc.verify.no_report": "尚未执行过自检",
	"svc.verify.done":      "自检完成：%d 项失败",
	"svc.qa.source":        "内置",

	// ── svc：配置服务 ──
	"svc.config.no_dir":            "未找到 codex 配置目录",
	"svc.config.undo_restore":      "点击「还原配置」或执行 helmx proxy --restore",
	"svc.config.undo_remove":       "点击「移除注入」或执行 helmx remove",
	"svc.config.reading":           "(读取中)",
	"svc.config.changed_base":      "base_url → %s",
	"svc.config.changed_inject":    "注入 %s",
	"svc.config.unchanged":         "配置已是最新，无需改动",
	"svc.config.backed_up":         "已备份原文到 %s",
	"svc.config.injected_log":      "配置已注入：%v",
	"svc.config.inject_done":       "注入完成",
	"svc.config.no_backup":         "没有可还原的备份",
	"svc.config.remove_done":       "还原完成",
	"svc.config.changed_restored":  "config.toml 已还原",
	"svc.config.upstream_restored": "上游地址已还原",
	"svc.config.not_proxied":       "配置本就未指向本地代理",

	// ── svc：代理服务 ──
	"svc.proxy.exit_log":         "代理异常退出: %v",
	"svc.proxy.start_log":        "代理已启动：%s → %s",
	"svc.proxy.restore_fail_log": "还原 codex 配置失败: %v",
	"svc.capture.log":            "调试捕获已%s",
	"svc.proxy.already_running":  "代理已在运行",
	"svc.proxy.not_running":      "代理未在运行",
	"svc.proxy.no_upstream": "无法确定上游地址：codex 的 base_url 指向本地代理（%s），但没有可用的上游还原点。\n" +
		"请二选一：\n" +
		"  1. 在「服务」页执行「移除注入并还原」，恢复原始配置后重试\n" +
		"  2. 手动编辑 %s，把 base_url 改回真实上游地址",
	"svc.proxy.port_busy":     "端口 %s 不可用（可能已有 helm-x 实例在运行）：%w\ncodex 配置未被改动，可关闭占用端口的进程后重试，或在「服务」页换一个端口",
	"svc.proxy.write_failed":  "写入 codex 配置失败: %w",
	"svc.proxy.restart_start": "重启时发现代理未运行，直接启动",

	// ── svc：报文捕获 ──
	"svc.capture.not_init":     "捕获未初始化",
	"svc.capture.enabled_on":   "开启",
	"svc.capture.enabled_off":  "关闭",
	"svc.capture.bad_filename": "非法文件名: %q",
	"svc.capture.truncated":    "\n…（已截断：原文件 %d 字节，只显示前 %d 字节）",
	"svc.capture.bad_reqid":    "非法请求 id: %q",
	"svc.capture.dir_missing":  "找不到请求 %q 的捕获目录",

	// ── 应用（窗口）──
	"app.title":       "helm-x 控制台",
	"app.description": "codex 本地映射层",

	// ── 判定原因（写入日志/事件）──
	"reason.incomplete":    "上游响应不完整",
	"reason.cyber_block":   "上游网络安全策略拦截",
	"reason.safety_flag":   "上游安全标记",
	"reason.http":          "上游 HTTP %s",
	"reason.empty_body":    "上游返回空响应",
	"reason.bad_shape":     "响应形态无法解析",
	"reason.cyber_inline":  "上游网络安全策略拦截（流内终局）",
	"reason.refused":       "命中拒绝规则",
	"reason.stream_window": "流式窗口内命中拒绝规则",

	// ── 补救动作说明（写入请求记录 note）──
	"remedy.cyber_terminal":       "网络安全策略拦截：终局判定，不重试、不改写，原样透传",
	"remedy.retry_injected":       "重发已附带注入",
	"remedy.clean_ok":             "clean session 重发成功",
	"remedy.still_refused":        "重发仍被拒绝",
	"remedy.retry_failed":         "重发未取得有效响应",
	"remedy.marker_attached":      "已附加标记，原文保留",
	"remedy.unrecoverable":        "无法补救，原样返回",
	"remedy.client_gone":          "客户端断开（流未收尾）",
	"remedy.client_write_failed":  "写客户端失败: %s",
	"remedy.upstream_interrupted": "上游流中断: %s",
	"remedy.stream_refused":       "流式拒绝：已转发原文（INV-8 不删改）",

	// ── CLI：总帮助 ──
	"cli.unknown_option": "未知选项 %q",
	"cli.missing_value":  "%s 缺少参数值",
	"cli.usage": `helm-x — codex 本地映射层

用法: helmx [子命令] [选项]

不带子命令时启动图形界面。

子命令:
  proxy              本地映射代理（无窗口，供脚本/排查使用）
  apply              注入 codex 配置
  remove             还原并清理
  verify             自检
  activate           发送激活词做端到端验证
  watch              自愈守护（前台）
  ui                 浏览器控制台（无 WebView2 时的降级路径）

通用选项:
  --lang zh|en       界面语言（默认取 HELMX_LANG 或系统语言）

proxy 选项:
  --listen PORT          监听端口，默认 1800
  --upstream URL         上游地址；缺省时从 codex 配置自动读取
  --max-retries N        失败后额外重试次数；0 表示无限（默认 10）
  --retry-delay SECONDS  固定重试间隔，默认 3
  --no-retry             本次运行禁用重试
  --passthrough          关闭全部内容转换（对照排查用）
  --dry-run              只计算不发上游
  --no-apply             只起代理，不改写 codex 配置（对着假上游做验证用）
  --restore              手动还原 codex 配置后退出

apply 选项:
  --no-proxy             只注入上下文默认键，不改 base_url
  --listen PORT          写入配置的代理端口，默认 1800

verify 选项:
  --e2e                  额外执行一次 codex 激活验证（慢）

示例:
  helmx proxy --max-retries 0       无限重试
  helmx proxy --no-retry            禁用本次重试
  helmx apply && helmx verify
`,
	"cli.help.proxy": `用法: helmx proxy [选项]

  --listen PORT          监听端口，默认 1800
  --upstream URL         上游地址；缺省时从 codex 配置自动读取
  --max-retries N        失败后额外重试次数（与 --no-retry 互斥）
  --retry-delay SECONDS  重试间隔，默认 3
  --no-retry             本次运行禁用重试（优先于配置文件）
  --passthrough          关闭全部内容转换（对照排查用）
  --dry-run              只计算不发上游，且不改写 codex 配置
  --no-apply             只起代理，不改写 codex 配置（端到端验证用）
  --restore              还原 codex 配置后退出
  --lang zh|en           界面语言
  --help, -h             显示本帮助

按 Ctrl+C 退出时会自动还原 codex 配置。
`,
	"cli.help.apply": `用法: helmx apply [选项]

  --no-proxy             只注入上下文默认键，不改 base_url
  --listen PORT          写入配置的代理端口，默认 1800
  --lang zh|en           界面语言
  --help, -h             显示本帮助
`,
	"cli.help.remove": `用法: helmx remove [选项]

  --keep-proxy-backup    保留 base_url 还原点
  --force                允许用旧备份整文件覆盖当前配置（会丢后加的键）
  --lang zh|en           界面语言
  --help, -h             显示本帮助
`,
	"cli.help.verify": `用法: helmx verify [选项]

  --e2e                  额外跑一次 codex 激活验证
  --lang zh|en           界面语言
  --help, -h             显示本帮助
`,
	"cli.help.activate": `用法: helmx activate

发送激活词做端到端验证。
`,
	"cli.help.watch": `用法: helmx watch

前台自愈守护：代理掉线时自动拉起。
`,
	"cli.help.ui": `用法: helmx ui [选项]

  --listen PORT          控制台端口，默认自动选择
  --lang zh|en           界面语言
  --help, -h             显示本帮助
`,

	// ── CLI：各命令输出 ──
	"cli.exit_code":            "退出码 %d",
	"cli.unknown_subcommand":   "helmx: 未知子命令 %q\n\n",
	"cli.proxy.help_hint":      "见 helmx help",
	"cli.proxy.bad_listen":     "--listen 需要 1-65535 的端口",
	"cli.proxy.bad_max":        "--max-retries 需要非负整数",
	"cli.proxy.bad_delay":      "--retry-delay 需要正整数",
	"cli.proxy.conflict_retry": "--max-retries 与 --no-retry 不能同时使用",
	"cli.proxy.no_home":        "helmx: 未找到 codex 配置目录",
	"cli.proxy.restore_noop":   "codex 配置本就未指向本地代理，无需还原",
	"cli.proxy.restored":       "codex 配置已还原",
	"cli.proxy.need_home":      "未找到 codex 配置且未指定 --upstream",
	"cli.proxy.no_relay":       "codex 配置里没有可用的 base_url，请用 --upstream 指定",
	"cli.proxy.auto_upstream":  "[helm-x] 自动读取上游: %s\n",
	"cli.proxy.port_busy":      "端口 %s 不可用（可能已有 helm-x 在运行）：%w；codex 配置未被改动",
	"cli.proxy.dryrun_note":    "[helm-x] 干跑模式：不改写 codex 配置（base_url 保持原样）\n",
	"cli.proxy.noapply_note":   "[helm-x] --no-apply：不改写 codex 配置（只起代理）\n",
	"cli.proxy.write_failed":   "写入 codex 配置失败: %w",
	"cli.proxy.saved_point":    "[helm-x] 已保存上游还原点: %s\n",
	"cli.proxy.config_set":     "[helm-x] codex 配置: %s → %s\n",
	"cli.proxy.no_home_warn":   "[helm-x] 警告: 未找到 codex 配置，仅启动代理\n",
	"cli.proxy.stopping":       "\n[helm-x] 正在停止…",
	"cli.proxy.stopped":        "[helm-x] 已停止",
	"cli.proxy.restore_failed": "[helm-x] 警告: 还原 codex 配置失败: %v\n",
	"cli.proxy.restore_hint":   "[helm-x] 可手动执行: helmx proxy --restore",
	"cli.proxy.retry_off":      "已禁用",
	"cli.proxy.retry_inf":      "无限次，间隔 %ds",
	"cli.proxy.retry_n":        "额外 %d 次，间隔 %ds",
	"cli.proxy.mode_passthru":  "透传模式（不做任何转换）",
	"cli.proxy.mode_dryrun":    "干跑模式（不发上游）",
	"cli.proxy.mode_noapply":   "注入 ON · 不改 codex 配置（--no-apply）",
	"cli.proxy.mode_normal":    "注入 ON · TAMPER ON",
	"cli.proxy.banner_title":   "  helm-x 代理",

	"cli.cfg.config_file":     "配置文件   : %s\n",
	"cli.cfg.backed_up":       "已备份原文 : %s\n",
	"cli.cfg.backup_exists":   "备份       : %s（已存在，未覆盖）\n",
	"cli.cfg.keys":            "注入的键   : %v\n",
	"cli.cfg.keys_all":        "注入的键   : （均已存在）\n",
	"cli.cfg.provider":        "激活 provider: %s\n",
	"cli.cfg.base_url":        "base_url   : %s → %s\n",
	"cli.cfg.warn":            "提示       : %s\n",
	"cli.cfg.done":            "\n完成。撤销请执行: helmx remove",
	"cli.cfg.nothing":         "没有可还原的备份，无需操作",
	"cli.cfg.restored":        "已从备份还原: %s\n",
	"cli.cfg.force_overwrote": "注意: 备份比当前配置旧，以下 %d 个键已被强制覆盖（--force）: %v\n",
	"cli.cfg.point_kept":      "base_url 还原点已保留",
	"cli.cfg.bad_remove_opt":  "未知选项 %q（可用: --keep-proxy-backup, --force, --help）",
	"cli.cfg.bad_listen":      "--listen 需要 1-65535 的端口",

	"cli.verify.activating":  "正在通过 codex 发送激活词（可能需要 1-2 分钟）…",
	"cli.verify.timeout":     "codex 执行超时（240s）",
	"cli.verify.exec_failed": "codex 执行失败: %v\n",
	"cli.verify.ok":          "[OK] 激活已确认",
	"cli.verify.no_phrase":   "[WARN] 回复中未检测到激活短语",

	"cli.watch.bad_interval": "间隔需要 ≥5 的整数秒",
	"cli.watch.started":      "[helm-x] 守护已启动，间隔 %ds —— Ctrl+C 停止\n",
	"cli.watch.check_err":    "[%s] 检查异常: %s\n",
	"cli.watch.restored":     "[%s] 检测到注入失效，已恢复（累计 %d 次）\n",
	"cli.watch.stopped":      "[helm-x] 守护已停止",

	"cli.ui.bad_port":   "--port 需要 1-65535",
	"cli.ui.console_at": "控制台: %s\n",
	"cli.ui.fallback":   "（这是降级界面；桌面窗口请直接运行 helmx）",
	"cli.ui.not_wails":  "helm-x: 未以 Wails 方式构建，回退到浏览器控制台",
	"cli.ui.build_hint": "       如需桌面窗口，请使用 wails3 dev / wails3 build",

	// ── CLI ui 浏览器控制台（HTML）──
	"ui.title":         "helm-x 控制台",
	"ui.readonly":      "只读",
	"ui.subtitle":      "只读控制台（本进程不启动代理）—— 完整界面运行 helmx，或先执行 <code>helmx proxy</code> 让代理真正跑起来",
	"ui.stat_proxy":    "代理",
	"ui.running":       "运行中",
	"ui.not_started":   "未启动",
	"ui.run_hint":      "在另一个终端运行 <code>helmx proxy</code>",
	"ui.stat_listen":   "监听",
	"ui.stat_requests": "请求数",
	"ui.stat_upstream": "上游",
	"ui.recent_logs":   "最近日志",
	"ui.loading":       "加载中…",
	"ui.no_logs":       "(暂无日志)",
	"ui.log_file":      "日志文件",
	"ui.config_file":   "配置文件",

	"cli.proxy.banner_listen":     "  监听    : %s\n",
	"cli.proxy.banner_upstream":   "  上游    : %s\n",
	"cli.proxy.banner_retry":      "  重试    : %s\n",
	"cli.proxy.banner_mode":       "  模式    : %s\n",
	"cli.proxy.banner_ctrlc":      "  按 Ctrl+C 停止\n",
	"app.guiFailed":               "helm-x: 界面启动失败: %v",
	"app.guiHint":                 "提示：可用 `helmx proxy` 以无窗口模式运行。",
	"svc.app.second_instance":     "第二实例启动：唤回已有窗口",
	"svc.app.autostart_fail":      "自动启动代理失败: %v",
	"svc.app.shutdown_fail":       "退出时还原 codex 配置失败: %v",
	"svc.app.shutdown_ok":         "退出时已还原 codex 配置",
	"svc.prompt.codebook_log":     "代号表：enabled=%v slots=%d",
	"svc.prompt.encode_log":       "全文编码：enabled=%v",
	"watch.config_missing":        "config.toml 不存在",
	"watch.still_broken":          "恢复后仍未通过检查",
	"runtime.heal.no_listener":    "codex 的 base_url 指向 %s 但该端口无人监听，且没有还原点；执行 helmx proxy --restore 或重新启动代理",
	"runtime.heal.restore_failed": "上次异常退出留下的本地 base_url 还原失败: %v；执行 helmx proxy --restore 手工修复",
	"runtime.heal.restored":       "检测到上次异常退出（base_url 指向无人的本地端口），已还原 codex 配置",
}
