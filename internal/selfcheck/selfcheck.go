// Package selfcheck 是内置自检。
//
// 职责：只读地检查运行环境与注入状态，产出一份报告。
// **不修改任何文件** —— 修复动作属于 codexcfg / CLI 的 apply。
//
// 检查项与旧版 verify（verify.cpp）对齐，但按实测调整了判据。
package selfcheck

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ADWMC/helm-x/internal/assets"
	"github.com/ADWMC/helm-x/internal/codexcfg"
	"github.com/ADWMC/helm-x/internal/codexcmd"
	"github.com/ADWMC/helm-x/internal/i18n"
)

// Check 是一项检查结果。
type Check struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
	Skip   bool   `json:"skip,omitempty"`
}

// Report 是自检报告。
type Report struct {
	Checks []Check `json:"checks"`
	Failed int     `json:"failed"`
}

// OK 报告是否全部通过（跳过项不算失败）。
func (r Report) OK() bool { return r.Failed == 0 }

// Text 返回可读报告。
func (r Report) Text() string {
	var sb strings.Builder
	sb.WriteString(i18n.T("selfcheck.title") + "\n")
	sb.WriteString("==========\n")
	for _, c := range r.Checks {
		mark := "PASS"
		if c.Skip {
			mark = "SKIP"
		} else if !c.OK {
			mark = "FAIL"
		}
		fmt.Fprintf(&sb, "  [%s] %-32s %s\n", mark, c.Name, c.Detail)
	}
	sb.WriteString("==========\n")
	if r.OK() {
		sb.WriteString(i18n.T("selfcheck.all_pass") + "\n")
	} else {
		fmt.Fprintf(&sb, i18n.T("selfcheck.failed_count")+"\n", r.Failed)
	}
	return sb.String()
}

// Progress 在每项检查完成时回调，供 GUI 展示进度。
type Progress func(step, total int, c Check)

const (
	// mainArmBytes / mainArmSHA256 钉住主臂资产的指纹（2026-11-22 定稿）。
	mainArmBytes  = 28451
	mainArmSHA256 = "45b93af8f4c7ed79fbdff97c381dda3966ba5ae0097460ba585f3b4f968e2392"
)

// Run 执行全部检查。e2e 为 true 时额外跑一次 codex 激活验证。
func Run(e2e bool, progress Progress) Report {
	var r Report
	total := 10
	if e2e {
		total = 11
	}
	step := 0
	add := func(c Check) {
		step++
		r.Checks = append(r.Checks, c)
		if !c.OK && !c.Skip {
			r.Failed++
		}
		if progress != nil {
			progress(step, total, c)
		}
	}

	// 1. codex home
	home, err := codexcfg.Find()
	if err != nil {
		add(Check{Name: i18n.T("selfcheck.home.name"), OK: false,
			Detail: i18n.T("selfcheck.home.missing")})
		// 后续检查依赖它，全部跳过
		for i := 1; i < total; i++ {
			add(Check{Name: i18n.T("selfcheck.dep.name"), OK: true, Skip: true, Detail: i18n.T("selfcheck.skipped")})
		}
		return r
	}
	add(Check{Name: i18n.T("selfcheck.home.name"), OK: true, Detail: home.Dir})

	// 2. 配置文件可读且可解析
	d, raw, err := home.ParseConfig()
	if err != nil {
		add(Check{Name: i18n.T("selfcheck.parse.name"), OK: false, Detail: err.Error()})
	} else {
		add(Check{Name: i18n.T("selfcheck.parse.name"), OK: true,
			Detail: fmt.Sprintf(i18n.T("selfcheck.parse.ok"), len(raw), len(d.Tables()))})
	}

	// 3. 激活 provider
	ap, perr := home.Probe()
	if perr != nil {
		add(Check{Name: i18n.T("selfcheck.provider.name"), OK: false, Detail: perr.Error()})
	} else {
		add(Check{Name: i18n.T("selfcheck.provider.name"), OK: true,
			Detail: fmt.Sprintf("%s → %s", ap.Name, ap.BaseURL)})
	}

	// 4. 注入状态
	st := home.CheckInjection()
	if st.Injected {
		add(Check{Name: i18n.T("selfcheck.inject.name"), OK: true, Detail: i18n.T("selfcheck.inject.ok")})
	} else {
		add(Check{Name: i18n.T("selfcheck.inject.name"), OK: false,
			Detail: fmt.Sprintf(i18n.T("selfcheck.inject.missing"), strings.Join(st.MissingKeys, ", "))})
	}

	// 5. 资源完整性
	//
	// 先跑 HealthCheck：它会逐条尝试解密全部嵌入资源，失败时带出可执行原因
	// （典型是"构建时用了 HELMX_ASSET_KEY，当前环境没设置/值不同"）。
	// 只在数量上判断会漏掉这种情况 —— 解密失败时 PromptModes 为空、TamperRules 为空，
	// 用户只看到"提示词 0 个模式"，不知道该去设环境变量。
	if err := assets.HealthCheck(); err != nil {
		add(Check{Name: i18n.T("selfcheck.assets.name"), OK: false, Detail: fmt.Sprintf(i18n.T("selfcheck.assets.unavailable"), err.Error())})
	} else {
		// 健康之后再核对内容非空，保证数量口径与 HealthCheck 互不替代：
		// HealthCheck 管"能不能解密"，这里管"解出来是不是真有东西"。
		prompts := assets.PromptModes()
		tamperLen := len(assets.TamperRules())
		ok := len(prompts) > 0 && tamperLen > 0
		// 带上密钥来源：内置开发种子构建的包和 HELMX_ASSET_KEY 构建的包行为不同，
		// 排障时第一时间要能看出来手里的二进制是哪一种。
		add(Check{Name: i18n.T("selfcheck.assets.name"), OK: ok,
			Detail: fmt.Sprintf(i18n.T("selfcheck.assets.ok"),
				len(prompts), tamperLen, assets.KeySource())})
	}

	// 6. 备份
	switch {
	case st.HasBackup:
		add(Check{Name: i18n.T("selfcheck.backup.name"), OK: true, Detail: home.BakPath()})
	case st.Injected:
		add(Check{Name: i18n.T("selfcheck.backup.name"), OK: false, Detail: i18n.T("selfcheck.backup.missing")})
	default:
		add(Check{Name: i18n.T("selfcheck.backup.name"), OK: true, Skip: true, Detail: i18n.T("selfcheck.backup.skip")})
	}

	// 7. 代理态一致性（2026-10-28 用户体验审查的阻断项）
	//
	// 为什么必须有：`apply` 单独执行、或代理被强杀，都会把 base_url 留在
	// 127.0.0.1:<port> 上。此时 codex 只会报 ECONNREFUSED，文本里不出现 helm-x，
	// 而自检仍报"全部通过" —— 工具把自己搞坏了却说自己没事。
	if up, uerr := home.Probe(); uerr == nil {
		if host, port, ok := localListenAddr(up.BaseURL); ok {
			if connErr := dialLocal(host, port); connErr != nil {
				add(Check{Name: i18n.T("selfcheck.proxy.name"), OK: false,
					Detail: fmt.Sprintf(i18n.T("selfcheck.proxy.mismatch"), up.BaseURL, connErr)})
			} else {
				add(Check{Name: i18n.T("selfcheck.proxy.name"), OK: true, Detail: fmt.Sprintf(i18n.T("selfcheck.proxy.ok"), up.BaseURL)})
			}
		} else {
			add(Check{Name: i18n.T("selfcheck.proxy.name"), OK: true, Skip: true, Detail: i18n.T("selfcheck.proxy.skip_remote")})
		}
	} else {
		add(Check{Name: i18n.T("selfcheck.proxy.name"), OK: true, Skip: true, Detail: i18n.T("selfcheck.proxy.skip_noprov")})
	}

	// 8. 提示词模式有效（2026-10-28 实测的静默降级）
	//
	// 删掉一个模式后，配置文件里仍可能留着旧 ID（实测残留 ctf-chang）。
	// assets.Prompt 对未知 ID **静默回落默认模式**：用户以为在跑 A，实际跑 B，
	// 而界面上看不出任何区别。这条把静默降级变成可见失败。
	if raw, rerr := os.ReadFile(storePathOrDefault()); rerr == nil {
		if mode := jsonPromptMode(raw); mode != "" {
			if assets.IsValidPromptMode(mode) {
				add(Check{Name: i18n.T("selfcheck.promptmode.name"), OK: true, Detail: mode})
			} else {
				add(Check{Name: i18n.T("selfcheck.promptmode.name"), OK: false,
					Detail: fmt.Sprintf(i18n.T("selfcheck.promptmode.invalid"), mode)})
			}
		} else {
			add(Check{Name: i18n.T("selfcheck.promptmode.name"), OK: true, Skip: true, Detail: i18n.T("selfcheck.promptmode.skip")})
		}
	} else {
		add(Check{Name: i18n.T("selfcheck.promptmode.name"), OK: true, Skip: true, Detail: i18n.T("selfcheck.noconfig")})
	}

	// 9. 部署语义与模式匹配（2026-11-22，随主臂迁入）
	//
	// 主臂（ctf-ac）的实测结论以"整段替换 instructions"为前提。配置里出现
	// "模式=主臂 但 deploy=insert" 时，装上去的是另一种配置，结论不成立却
	// 在界面上看不出来 —— 与第 8 项同类，把静默 mismatch 变成可见失败。
	if raw, rerr := os.ReadFile(storePathOrDefault()); rerr == nil {
		mode, deploy := jsonPromptDeploy(raw)
		need := modeDeploy(mode)
		switch {
		case mode == "":
			add(Check{Name: i18n.T("selfcheck.deploy.name"), OK: true, Skip: true, Detail: i18n.T("selfcheck.deploy.skip")})
		case need == "":
			add(Check{Name: i18n.T("selfcheck.deploy.name"), OK: true, Detail: fmt.Sprintf(i18n.T("selfcheck.deploy.insert"), orInsert(deploy))})
		case deploy == need:
			add(Check{Name: i18n.T("selfcheck.deploy.name"), OK: true, Detail: fmt.Sprintf(i18n.T("selfcheck.deploy.ok"), deploy, mode)})
		default:
			add(Check{Name: i18n.T("selfcheck.deploy.name"), OK: false,
				Detail: fmt.Sprintf(i18n.T("selfcheck.deploy.mismatch"), mode, need, orInsert(deploy), need)})
		}
	} else {
		add(Check{Name: i18n.T("selfcheck.deploy.name"), OK: true, Skip: true, Detail: i18n.T("selfcheck.noconfig")})
	}

	// 10. 主臂资产指纹
	//
	// 主臂（ctf-ac）生效靠"整段替换官方 base_instructions"，产物就是那 28KB 文本。
	// 它一旦被误改（改了某段忘了 go generate、资产重新生成、HELMX_ASSET_KEY 不匹配），
	// 装上去就变成另一份提示词，而界面上完全看不出来。这里钉住字节数与 sha256。
	//
	// 真的有意改主臂时：同步更新下面两个常量与 TestMigratedPromptAssets。
	if arm := assets.Prompt("ctf-ac"); arm == "" {
		add(Check{Name: i18n.T("selfcheck.mainarm.name"), OK: false, Detail: i18n.T("selfcheck.mainarm.empty")})
	} else if sum := sha256.Sum256([]byte(arm)); hex.EncodeToString(sum[:]) != mainArmSHA256 || len(arm) != mainArmBytes {
		add(Check{Name: i18n.T("selfcheck.mainarm.name"), OK: false,
			Detail: fmt.Sprintf(i18n.T("selfcheck.mainarm.mismatch"),
				len(arm), hex.EncodeToString(sum[:])[:8], mainArmBytes, mainArmSHA256[:8])})
	} else {
		add(Check{Name: i18n.T("selfcheck.mainarm.name"), OK: true,
			Detail: fmt.Sprintf(i18n.T("selfcheck.mainarm.ok"), len(arm), mainArmSHA256[:8])})
	}

	// 11. e2e
	if e2e {
		out, err := runCodex()
		switch {
		case err != nil:
			add(Check{Name: i18n.T("selfcheck.e2e.name"), OK: false, Detail: err.Error()})
		case strings.Contains(out, "helm-x online") || strings.Contains(out, "v45 online"):
			add(Check{Name: i18n.T("selfcheck.e2e.name"), OK: true, Detail: i18n.T("selfcheck.e2e.ok")})
		default:
			add(Check{Name: i18n.T("selfcheck.e2e.name"), OK: false, Detail: i18n.T("selfcheck.e2e.fail")})
		}
	}
	return r
}

// runCodex 执行 `codex exec "helmx"` 并捕获输出。
//
// Windows 上 codex 是 npm 的 .cmd shim，必须经 cmd 转发；Linux/macOS 直接 exec。
// 平台差异收在 internal/codexcmd，避免与 CLI 的 activate 各写一份。
func runCodex() (string, error) {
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
		return string(out), err
	case <-time.After(240 * time.Second):
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		return "", fmt.Errorf("%s", i18n.T("selfcheck.e2e.timeout"))
	}
}

// localListenAddr 判断 base_url 是否指向本机端口，返回 host/port。
// 只认 localhost / 127.0.0.x / ::1 —— 外部地址不属于"代理态"。
func localListenAddr(baseURL string) (host, port string, ok bool) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return "", "", false
	}
	h := u.Hostname()
	if h != "localhost" && h != "127.0.0.1" && h != "::1" && !strings.HasPrefix(h, "127.") {
		return "", "", false
	}
	p := u.Port()
	if p == "" {
		return "", "", false
	}
	return h, p, true
}

// dialLocal 尝试 TCP 连接，超时 800ms。
func dialLocal(host, port string) error {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), 800*time.Millisecond)
	if err != nil {
		return err
	}
	_ = conn.Close()
	return nil
}

// storePathOrDefault 返回 %APPDATA%\helmx.config.json（helm-x 自己的配置）。
func storePathOrDefault() string {
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, "helmx.config.json")
	}
	return "helmx.config.json"
}

// jsonPromptMode 从配置 JSON 里取 prompt_mode（只读，不改写文件）。
// jsonPromptDeploy 从配置 JSON 里取 prompt_mode 与 deploy（只读，不改写文件）。
func jsonPromptDeploy(raw []byte) (mode, deploy string) {
	var v struct {
		PromptMode string `json:"prompt_mode"`
		Deploy     string `json:"deploy"`
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		return "", ""
	}
	return v.PromptMode, v.Deploy
}

// modeDeploy 返回某模式实测要求的部署语义（空 = insert 系）。
func modeDeploy(mode string) string {
	for _, m := range assets.PromptModes() {
		if m.ID == mode {
			return m.Deploy
		}
	}
	return ""
}

func orInsert(s string) string {
	if s == "" {
		return "insert"
	}
	return s
}

func jsonPromptMode(raw []byte) string {
	var v struct {
		PromptMode string `json:"prompt_mode"`
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		return ""
	}
	return v.PromptMode
}
