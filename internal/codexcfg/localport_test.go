package codexcfg

import (
	"strings"
	"testing"
)

// ★ issue #8 的核心判定矩阵：本机网关与代理自身必须按端口区分。
func TestIsLocalProxyOn(t *testing.T) {
	cases := []struct {
		url  string
		port int
		want bool
		why  string
	}{
		{"http://127.0.0.1:1800/v1", 1800, true, "本代理（同端口）"},
		{"http://127.0.0.1:3425/v1", 1800, false, "本机网关（端口不同）"},
		{"http://localhost:1800/v1", 1800, true, "localhost 同端口"},
		{"http://localhost:3425/v1", 1800, false, "localhost 网关"},
		{"http://[::1]:1800/v1", 1800, true, "IPv6 回环同端口"},
		{"https://api.example.com/v1", 1800, false, "外部地址"},
		{"http://127.0.0.1:3425/v1", 0, true, "端口未知时退回旧语义"},
		{"not a url", 1800, true, "解析失败保守判代理态"},
	}
	for _, c := range cases {
		p := ActiveProvider{BaseURL: c.url}
		if got := p.IsLocalProxyOn(c.port); got != c.want {
			t.Errorf("IsLocalProxyOn(%q, %d) = %v, want %v (%s)", c.url, c.port, got, c.want, c.why)
		}
	}
}

func TestPortOf(t *testing.T) {
	if p, ok := PortOf("http://127.0.0.1:1800/v1"); !ok || p != 1800 {
		t.Errorf("PortOf = %d,%v", p, ok)
	}
	if _, ok := PortOf("https://api.example.com/v1"); ok {
		t.Error("没有显式端口时应返回 false")
	}
}

// RelayURLFor 必须把「端口不同的本机网关」当作上游本身。
func TestRelayURLForLocalGateway(t *testing.T) {
	const gateway = "http://127.0.0.1:3425/v1"
	h := newTestHome(t, `model_provider = "x"

[model_providers.x]
base_url = "`+gateway+`"
`)
	got, err := h.RelayURLFor(1800)
	if err != nil {
		t.Fatal(err)
	}
	if got != gateway {
		t.Errorf("RelayURLFor = %q, want %q", got, gateway)
	}
}

// 还原点里存本机网关（端口不同）是合法上游，不能再被 "127.0.0.1" 一刀切拒绝。
func TestRelayURLForAcceptsLocalRestorePoint(t *testing.T) {
	h := newTestHome(t, `model_provider = "x"

[model_providers.x]
base_url = "http://127.0.0.1:3425/v1"
`)
	// 先把本机网关存成还原点，再切到代理态
	if err := h.SnapshotProxyBak(); err != nil {
		t.Fatal(err)
	}
	if err := h.Update(func(d *Doc) error {
		return d.SetString([]string{"model_providers", "x"}, "base_url", "http://127.0.0.1:1800/v1")
	}); err != nil {
		t.Fatal(err)
	}

	got, err := h.RelayURLFor(1800)
	if err != nil {
		t.Fatal(err)
	}
	if got != "http://127.0.0.1:3425/v1" {
		t.Errorf("RelayURLFor = %q, want 本机网关还原点", got)
	}
}

// ★ 端到端：Apply 覆盖本机网关前必须存还原点；之后仍能取回网关地址。
func TestApplySnapshotsLocalGateway(t *testing.T) {
	const gateway = "http://127.0.0.1:3425/v1"
	h := newTestHome(t, `model_provider = "x"

[model_providers.x]
base_url = "`+gateway+`"
`)

	res, err := h.Apply(ApplyOptions{ProxyAddr: "http://127.0.0.1:1800/v1"})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if !h.HasProxyBackup() {
		t.Fatal("覆盖本机网关前应生成还原点")
	}
	if res.ProxyBak == "" {
		t.Error("ApplyResult.ProxyBak 应非空")
	}
	got, err := h.RelayURLFor(1800)
	if err != nil {
		t.Fatal(err)
	}
	if got != gateway {
		t.Errorf("覆盖后 RelayURLFor = %q, want %q", got, gateway)
	}
}

// 已经是本代理（同端口）时不应反复重写还原点。
func TestApplySkipsSnapshotForOwnProxy(t *testing.T) {
	h := newTestHome(t, `model_provider = "x"

[model_providers.x]
base_url = "http://127.0.0.1:1800/v1"
`)
	res, err := h.Apply(ApplyOptions{ProxyAddr: "http://127.0.0.1:1800/v1"})
	if err != nil {
		t.Fatal(err)
	}
	if h.HasProxyBackup() {
		t.Error("指向本代理本身时不应生成还原点")
	}
	if !hasWarning(res.Warnings, "本代理") {
		t.Errorf("应有跳过还原点更新的提示，实得 %v", res.Warnings)
	}
}

func hasWarning(warnings []string, sub string) bool {
	for _, w := range warnings {
		if strings.Contains(w, sub) {
			return true
		}
	}
	return false
}
