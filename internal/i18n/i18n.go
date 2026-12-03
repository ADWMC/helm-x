// Package i18n 提供进程级的界面文案本地化（当前支持简体中文与英文）。
//
// 设计要点：
//   - 无任何依赖，可被 selfcheck / svc / cli / proxy 等包引用。
//   - 当前语言是进程级状态（atomic.Value），GUI 切换语言时由 svc 写入；
//     CLI 启动时按 --lang / 环境变量写入。
//   - 所有文案集中在 messages_zh.go / messages_en.go 的扁平 key → 模板表里。
//     模板可含 fmt 占位符（%s / %d / %q），由 T 用 fmt.Sprintf 填充。
//   - 找不到 key 时回落到中文，再回落到 key 本身，绝不 panic。
//
// 这只是界面文案层：提示词正文、TAMPER 规则、判定色/形状等属于"数据/协议"，
// 不在这里翻译（提示词与规则是工具的载荷，翻译会改变其行为）。
package i18n

import (
	"fmt"
	"os"
	"strings"
	"sync/atomic"
)

// Locale 是受支持的语言标识。
type Locale string

const (
	// ZH 是简体中文（默认）。
	ZH Locale = "zh-CN"
	// EN 是英文。
	EN Locale = "en"
)

var supported = []Locale{ZH, EN}

var current atomic.Value // 存放 Locale

func init() {
	current.Store(ZH)
}

// Supported 返回全部受支持的语言（顺序稳定）。
func Supported() []Locale {
	out := make([]Locale, len(supported))
	copy(out, supported)
	return out
}

// Normalize 把任意语言标签归一到受支持的 Locale。
//
// 接受 "zh"、"zh-CN"、"zh-Hans"、"en"、"en-US"、"english" 等；
// 无法识别时返回空串（调用方据此忽略该输入）。
func Normalize(tag string) Locale {
	t := strings.ToLower(strings.TrimSpace(tag))
	if t == "" {
		return ""
	}
	// 去掉地区/脚本后缀，只看主语言
	if i := strings.IndexAny(t, "-_"); i >= 0 {
		t = t[:i]
	}
	switch t {
	case "zh", "cn", "chinese", "chs", "chi":
		return ZH
	case "en", "eng", "english":
		return EN
	}
	return ""
}

// Get 返回当前语言。
func Get() Locale {
	if v, ok := current.Load().(Locale); ok {
		return v
	}
	return ZH
}

// Set 设置当前语言。非法值被忽略并返回当前语言。
func Set(tag string) Locale {
	if l := Normalize(tag); l != "" {
		current.Store(l)
		return l
	}
	return Get()
}

// DetectFromEnv 从环境变量探测语言：HELMX_LANG 优先，其次 LC_ALL/LC_MESSAGES/LANG。
//
// 都识别不出时返回默认中文。
func DetectFromEnv() Locale {
	for _, k := range []string{"HELMX_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(k); v != "" {
			if l := Normalize(v); l != "" {
				return l
			}
		}
	}
	return ZH
}

// T 用当前语言翻译 key，并按 args 填充模板占位符。
func T(key string, args ...any) string {
	return TFor(Get(), key, args...)
}

// TFor 用指定语言翻译 key（用于需要固定语言的场合，比如给前端同时回两种）。
func TFor(locale Locale, key string, args ...any) string {
	s, ok := messages[locale][key]
	if !ok {
		// 回落到中文，再回落到 key 本身
		if s, ok = messages[ZH][key]; !ok {
			s = key
		}
	}
	if len(args) == 0 {
		return s
	}
	return fmt.Sprintf(s, args...)
}

// Has 报告某语言下是否存在 key（测试用）。
func Has(locale Locale, key string) bool {
	_, ok := messages[locale][key]
	return ok
}
