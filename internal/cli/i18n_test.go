package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// TestRunHelpLanguage 锁住 CLI 的语言选择：--lang 优先于默认中文。
func TestRunHelpLanguage(t *testing.T) {
	t.Setenv("HELMX_LANG", "")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "")

	var zh bytes.Buffer
	if code := Run(context.Background(), []string{"help"}, &zh, &zh); code != 0 {
		t.Fatalf("help exit = %d", code)
	}
	if !strings.Contains(zh.String(), "用法:") {
		t.Errorf("中文帮助缺少“用法:”: %s", zh.String())
	}

	var en bytes.Buffer
	if code := Run(context.Background(), []string{"--lang", "en", "help"}, &en, &en); code != 0 {
		t.Fatalf("help exit = %d", code)
	}
	if !strings.Contains(en.String(), "Usage:") {
		t.Errorf("英文帮助缺少“Usage:”: %s", en.String())
	}
}

// TestSubUsageLanguage 锁住子命令帮助也走同一套语言。
func TestSubUsageLanguage(t *testing.T) {
	var en bytes.Buffer
	if code := Run(context.Background(), []string{"proxy", "--lang=en", "--help"}, &en, &en); code != 0 {
		t.Fatalf("proxy --help exit = %d", code)
	}
	if !strings.Contains(en.String(), "Usage: helmx proxy") {
		t.Errorf("英文子命令帮助不正确: %s", en.String())
	}
}
