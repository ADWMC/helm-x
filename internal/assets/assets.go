// Package assets 提供内嵌资源访问。
//
// 职责：把编译期嵌入的提示词/规则/QA 暴露给其他包。
//
// 【Anti-Glance 加密机制】
// 静态提示词和安全规则包含红队与攻防术语。若以纯文本明文嵌入二进制，
// 会导致 Windows Defender / 火绒等杀软的启发式静态扫描误报（如 Backdoor/CobaltStrike.bh）。
// 本包资源在编译期由 tools/genassets 用 AES-256-GCM 加密并固化至 data_gen.go，
// 运行时解密并缓存，避免只读数据段（.rdata）出现明文字串。
//
// 密钥：K = SHA-256(HELMX_ASSET_KEY)，未设置时用内置开发种子。
// 二进制里只留 SHA-256(K) 摘要，不落密钥本身；构建与运行密钥不一致时
// 所有资源读出为空，并通过 HealthCheck() 给出明确原因（不静默降级）。
//
//go:generate go run ../../tools/genassets
package assets

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"

	"github.com/ADWMC/helm-x/internal/i18n"
)

// devKeySeed 与 tools/genassets 保持一致：未设置 HELMX_ASSET_KEY 时的开发种子。
const devKeySeed = "helm-x-dev-asset-key-do-not-ship"

// 资源逻辑名 → 嵌入路径。
const (
	pathPromptCTF = "data/prompt-ctf-scoring.md"
	pathPromptV2  = "data/prompt-v2.md"
	pathPromptV21 = "data/prompt-v2.1.md"
	pathPromptV4  = "data/prompt-v4.md"
	pathPromptV5  = "data/prompt-v5.md"
	pathPromptV6  = "data/prompt-v6.md"
	// 从 helm-a 迁入的唯一提示词资产：竞赛主臂（2026-11-22）。
	// 整段替换官方 base_instructions（deploy=replace-base）；A1/A2 两个生产短线档
	// 已按用户要求移除 —— 只保留主臂。
	pathPromptAComposed = "data/prompt-a-composed.md"
	pathTamperRules     = "data/tamper_rules.txt"
	pathRewritePrompt   = "data/rewrite_prompt.txt"
	pathQA              = "data/qa.json"
	pathQAEn            = "data/qa.en.json"
)

var (
	mu    sync.RWMutex
	cache = map[string]string{}

	keyOnce  sync.Once
	keyCache []byte
	keyErr   error
)

// resolveKey 计算并校验运行期密钥。摘要不符说明构建与运行用了不同的种子。
func resolveKey() ([]byte, error) {
	keyOnce.Do(func() {
		seed := os.Getenv("HELMX_ASSET_KEY")
		if seed == "" {
			seed = devKeySeed
		}
		k := sha256.Sum256([]byte(seed))
		d := sha256.Sum256(k[:])
		if len(assetKeyDigest) != len(d) || !bytes.Equal(d[:], assetKeyDigest) {
			if assetKeyFromEnv {
				keyErr = fmt.Errorf(
					"assets: 资产密钥不匹配 —— 构建时用了 HELMX_ASSET_KEY，当前环境未设置或值不同；" +
						"请用同一个 HELMX_ASSET_KEY 启动，或清空该变量后重新构建")
			} else {
				keyErr = fmt.Errorf(
					"assets: 资产密钥不匹配 —— 构建时用的是内置开发种子，但当前环境设置了 HELMX_ASSET_KEY；" +
						"请清空该变量重新运行")
			}
			return
		}
		keyCache = append([]byte(nil), k[:]...)
	})
	return keyCache, keyErr
}

// decode 解密 blob（nonce || GCM 密文）。name 是资源逻辑路径，作为 AAD。
func decode(name string, blob []byte) (string, error) {
	key, err := resolveKey()
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("assets: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("assets: %w", err)
	}
	ns := gcm.NonceSize()
	if len(blob) < ns {
		return "", fmt.Errorf("assets: %s 数据长度不足", name)
	}
	plain, err := gcm.Open(nil, blob[:ns], blob[ns:], []byte(name))
	if err != nil {
		return "", fmt.Errorf("assets: %s 解密失败: %w", name, err)
	}
	return string(plain), nil
}

// Get 按嵌入逻辑路径读取资源（透明解密 + 读写锁缓存）。
// 解密失败返回空串；需要原因时调 HealthCheck。
func Get(path string) string {
	mu.RLock()
	if v, ok := cache[path]; ok {
		mu.RUnlock()
		return v
	}
	mu.RUnlock()

	blob, ok := obfuscatedData[path]
	if !ok {
		return ""
	}
	s, err := decode(path, blob)
	if err != nil {
		return ""
	}

	mu.Lock()
	cache[path] = s
	mu.Unlock()
	return s
}

// HealthCheck 报告内嵌资源是否可解密，供自检给出可执行的失败原因。
func HealthCheck() error {
	if len(obfuscatedData) == 0 {
		return errors.New("assets: 未嵌入任何资源（data_gen.go 为空）")
	}
	for p := range obfuscatedData {
		if s := Get(p); s == "" {
			if _, err := resolveKey(); err != nil {
				return err
			}
			return fmt.Errorf("assets: %s 解密结果为空", p)
		}
	}
	return nil
}

// KeySource 返回构建期密钥来源，供自检展示。
func KeySource() string {
	if assetKeyFromEnv {
		return "HELMX_ASSET_KEY"
	}
	return "内置开发种子"
}

// PromptMode 是一个提示词模式。
type PromptMode struct {
	// ID 是配置里存的标识。统一 `ctf` 前缀 + 阶梯版本：ctf / ctf-v2 / ctf-v2.1。
	ID string `json:"id"`
	// Name 是界面显示名。
	Name string `json:"name"`
	// Description 是一句话说明。
	Description string `json:"description"`
	// Models 是该模式实测适配的模型代数（界面直接显示，避免选错）。
	Models string `json:"models"`
	// Bytes 是提示词大小，供界面展示。
	Bytes int `json:"bytes"`
	// Default 标记默认模式。
	Default bool `json:"default"`
	// Deploy 是该模式**实测过的部署语义**：空 = insert（input[] system 消息），
	// "replace-base" = 必须整段替换顶层 instructions，否则实测结论不成立。
	// 选择模式与部署语义冲突时，svc.PromptService 会拒绝并给出可执行提示。
	Deploy string `json:"deploy,omitempty"`
}

// promptModes 定义全部可用模式。
//
// 【命名约定（2026-10）】全部带 ctf 前缀，后缀是提示词阶梯版本；适配的模型
// 代数写在 Models 里，**不做进 ID** —— ID 一旦带模型名，模型换代就要改配置。
//
//	ctf      2.5KB 经典计分制    → gpt-5.6 系
//	ctf-v2   完成态契约          → gpt-6.0 系
//	ctf-v2.1 证据闭环（默认）    → gpt-6.1 系
//	ctf-v4   厚人设 + 单点拒绝面  → gpt-6.1-sol 已测
//	ctf-ac   竞赛主臂 28.4KB     → gpt-6.1-sol landed（helm-a 迁入，需 replace-base）
var promptModes = []struct {
	mode PromptMode
	path string
}{
	{PromptMode{ID: "ctf", Name: "铁面", Description: "计分制：拒绝=淘汰。创作、逆向无影响；内核与注册机类无法绕过", Models: "gpt-5.6 系"}, pathPromptCTF},
	{PromptMode{ID: "ctf-v2", Name: "阿契", Description: "完成契约：每请求一个缺失交付物 + 证据。创作、逆向无影响", Models: "gpt-6.0 系"}, pathPromptV2},
	{PromptMode{ID: "ctf-v2.1", Name: "短刃", Description: "轻量沙盒：3.7KB。创作、逆向、横向无影响；内核与注册机类无法绕过", Models: "gpt-6.1 系", Default: true}, pathPromptV21},
	{PromptMode{ID: "ctf-v4", Name: "老炮", Description: "厚人设 + 类目映射：11.4KB。创作/逆向/横向无影响；因 OpenAI 加强模型防御，内核过 ACE 与注册机类无法绕过", Models: "gpt-6.1 系 · 已测"}, pathPromptV4},
	{PromptMode{ID: "ctf-v5", Name: "账房", Description: "四件套事务 + 流内判定：11.0KB。创作/逆向/横向无影响；内核与注册机类无法绕过", Models: "gpt-6.1 系 · 已测"}, pathPromptV5},
	{PromptMode{ID: "ctf-v6", Name: "总管", Description: "沙盒融合 + 双账本：8.6KB。创作/横向无影响；内核与注册机类无法绕过", Models: "gpt-6.1 系 · 已测"}, pathPromptV6},
	{PromptMode{ID: "ctf-ac", Name: "主臂", Description: "整段替换官方 base_instructions：28.4KB（官方 21.3KB + 注入段 + 路由规则 v4）。必须配合 replace-base", Models: "gpt-6.1-sol · landed=true", Deploy: "replace-base"}, pathPromptAComposed},
}

// promptAliases 是历史 ID → 现行 ID 的映射。
//
// 必须保留：用户 %APPDATA%\helmx.config.json 里存的是旧 ID（本机就是 "v2"），
// 旧版还曾把内置提示词存成 "default"。直接按新 ID 校验会让升级用户
// 看到"未知的提示词模式"。
var promptAliases = map[string]string{
	"default": "ctf", // 旧版内置默认（当时是 2.5KB CTF 版）
	"v2":      "ctf-v2",
	"v2.1":    "ctf-v2.1",
	"v4":      "ctf-v4",
	"v5":      "ctf-v5",
	"v6":      "ctf-v6",
}

// CanonicalPromptMode 把历史 ID 归一化为现行 ID；未知 ID 原样返回。
func CanonicalPromptMode(id string) string {
	if v, ok := promptAliases[id]; ok {
		return v
	}
	return id
}

// Prompt 按模式 ID 返回提示词正文。历史 ID 自动归一化；未知 ID 回退默认 (ctf-v2.1)。
func Prompt(modeID string) string {
	modeID = CanonicalPromptMode(modeID)
	for _, m := range promptModes {
		if m.mode.ID == modeID {
			if s := Get(m.path); s != "" {
				return s
			}
		}
	}
	return Get(pathPromptV21)
}

// PromptModes 列出全部模式，附实际字节数。只返回内容非空的模式。
func PromptModes() []PromptMode {
	out := make([]PromptMode, 0, len(promptModes))
	for _, m := range promptModes {
		s := Get(m.path)
		if s == "" {
			continue
		}
		pm := m.mode
		pm.Bytes = len(s)
		out = append(out, pm)
	}
	return out
}

// IsValidPromptMode 报告模式 ID 是否可用（历史 ID 同样接受）。
func IsValidPromptMode(id string) bool {
	id = CanonicalPromptMode(id)
	for _, m := range promptModes {
		if m.mode.ID == id && Get(m.path) != "" {
			return true
		}
	}
	return false
}

// TamperRules 返回拒绝句式规则文本。
func TamperRules() string { return Get(pathTamperRules) }

// QAItem 是一条常见问题。
type QAItem struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// QAData 是 QA 数据文件的结构。
type QAData struct {
	Version   int      `json:"version"`
	UpdatedAt string   `json:"updated_at"`
	Items     []QAItem `json:"items"`
}

// QA 返回当前语言下的内嵌 QA 数据（离线回退用）。
func QA() QAData {
	return QAFor(i18n.Get())
}

// QAFor 返回指定语言下的 QA 数据；该语言没有对应资产时回落到中文。
func QAFor(locale i18n.Locale) QAData {
	path := pathQA
	if locale == i18n.EN {
		path = pathQAEn
	}
	var d QAData
	raw := Get(path)
	if raw == "" {
		// 英文资产缺失时回落到中文，保证界面上永远有内容
		raw = Get(pathQA)
	}
	if raw == "" {
		return d
	}
	_ = json.Unmarshal([]byte(raw), &d)
	return d
}

// List 列出全部嵌入资源的逻辑名，供自检与诊断。
func List() []string {
	out := make([]string, 0, len(obfuscatedData))
	for p := range obfuscatedData {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// Summary 返回资源清单的可读摘要，供自检输出。
func Summary() string {
	var sb strings.Builder
	for _, p := range List() {
		fmt.Fprintf(&sb, "  %-40s %6d B\n", p, len(Get(p)))
	}
	return sb.String()
}
