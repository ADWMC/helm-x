package i18n

import "testing"

// TestKeyParity 保证中英两套文案的 key 完全一致 —— 漏翻会在这里暴露，
// 而不是等到运行时回落到另一种语言。
func TestKeyParity(t *testing.T) {
	for k := range zhMessages {
		if _, ok := enMessages[k]; !ok {
			t.Errorf("英文缺少 key: %q", k)
		}
	}
	for k := range enMessages {
		if _, ok := zhMessages[k]; !ok {
			t.Errorf("中文缺少 key: %q", k)
		}
	}
}

func TestNormalize(t *testing.T) {
	cases := map[string]Locale{
		"zh": ZH, "zh-CN": ZH, "zh-Hans": ZH, "cn": ZH, "chinese": ZH,
		"en": EN, "en-US": EN, "English": EN, "eng": EN,
		"": "", "fr": "", "de-DE": "",
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFallbackAndFormat(t *testing.T) {
	Set("en")
	if got := T("selfcheck.parse.ok", 12, 3); got != "12 bytes / 3 tables" {
		t.Errorf("EN format = %q", got)
	}
	Set("zh-CN")
	if got := T("selfcheck.parse.ok", 12, 3); got != "12 字节 / 3 个表" {
		t.Errorf("ZH format = %q", got)
	}
	// 未知 key 原样返回
	if got := T("no.such.key"); got != "no.such.key" {
		t.Errorf("unknown key = %q", got)
	}
	// 空 args 不执行 Sprintf（避免 % 被当成格式符）
	if got := T("selfcheck.title"); got != "helm-x 自检" {
		t.Errorf("title = %q", got)
	}
}

func TestDetectDefault(t *testing.T) {
	t.Setenv("HELMX_LANG", "")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "")
	if got := DetectFromEnv(); got != ZH {
		t.Errorf("default locale = %q, want %q", got, ZH)
	}
	t.Setenv("LANG", "en_US.UTF-8")
	if got := DetectFromEnv(); got != EN {
		t.Errorf("LANG=en locale = %q, want %q", got, EN)
	}
	t.Setenv("HELMX_LANG", "zh-CN")
	if got := DetectFromEnv(); got != ZH {
		t.Errorf("HELMX_LANG=zh locale = %q, want %q", got, ZH)
	}
}
