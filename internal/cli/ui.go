package cli

import (
	"context"
	"fmt"
	"html/template"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ADWMC/helm-x/internal/i18n"
	"github.com/ADWMC/helm-x/internal/proxy"
)

// runUI 实现 `helmx ui`：浏览器控制台。
//
// 这是 WebView2 不可用时的降级路径（RISKS.md R-6），
// 不是主界面 —— 主界面是 Wails 桌面窗口（RunGUI）。
//
// 职责：起一个极简 HTTP 服务，把运行时状态渲染成页面。
// 不做复杂交互：查看状态、看日志、看请求记录。写操作仍走 CLI。
func runUI(ctx context.Context, args []string, stdout io.Writer) error {
	port := 8090
	for i := 0; i < len(args); i++ {
		// --listen 与 --port 同义（2026-10-28：其它子命令都用 --listen，
		// 只有 ui 用 --port，用户按习惯敲 --listen 会报"未知选项"）。
		if args[i] == "--port" || args[i] == "--listen" {
			v, err := nextArg(args, &i, args[i])
			if err != nil {
				return &ExitError{Code: 2, Err: err}
			}
			p, cerr := strconv.Atoi(v)
			if cerr != nil || p <= 0 || p > 65535 {
				return &ExitError{Code: 2, Err: fmt.Errorf("%s", i18n.T("cli.ui.bad_port"))}
			}
			port = p
		} else {
			return &ExitError{Code: 2, Err: fmt.Errorf(i18n.T("cli.unknown_option"), args[i])}
		}
	}

	rt := newRuntime(stdout)
	defer rt.Close()

	upstream := i18n.T("ui.not_started")
	if home, ok := rt.Home(); ok {
		if relay, err := home.RelayURLFor(rt.Store.Get().ListenPort); err == nil && relay != "" {
			upstream = relay
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		data := uiData{
			Lang:      string(i18n.Get()),
			Labels:    uiLabelsFor(),
			Upstream:  upstream,
			LogPath:   rt.Logger.Path(),
			ConfigURL: rt.Store.Path(),
		}
		if e := rt.Engine(); e != nil {
			st := e.Stats()
			data.Running = st.Running
			data.Listen = st.Listen
			data.Requests = st.Requests
			data.ByClass = st.ByClass
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = uiTemplate.Execute(w, data)
	})
	mux.HandleFunc("/api/log", func(w http.ResponseWriter, r *http.Request) {
		lines := rt.Logger.Tail(300)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte("{\"lines\":["))
		for i, l := range lines {
			if i > 0 {
				_, _ = w.Write([]byte(","))
			}
			fmt.Fprintf(w, "{\"ts\":%q,\"level\":%q,\"text\":%q}",
				l.TS.Format("15:04:05"), l.Level, l.Text)
		}
		_, _ = w.Write([]byte("]}"))
	})

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	url := fmt.Sprintf("http://127.0.0.1:%d/", port)
	fmt.Fprintf(stdout, i18n.T("cli.ui.console_at"), url)
	fmt.Fprintln(stdout, i18n.T("cli.ui.fallback"))

	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()
	openBrowser(url)

	if err := srv.Serve(ln); err != nil && !strings.Contains(err.Error(), "Server closed") {
		return err
	}
	return nil
}

// uiLabels 是降级控制台页面需要的本地化文案。
type uiLabels struct {
	Title      string
	Readonly   string
	Subtitle   string
	Proxy      string
	Running    string
	NotStarted string
	RunHint    string
	Listen     string
	Requests   string
	Upstream   string
	RecentLogs string
	Loading    string
	NoLogs     string
	LogFile    string
	ConfigFile string
}

func uiLabelsFor() uiLabels {
	return uiLabels{
		Title:      i18n.T("ui.title"),
		Readonly:   i18n.T("ui.readonly"),
		Subtitle:   i18n.T("ui.subtitle"),
		Proxy:      i18n.T("ui.stat_proxy"),
		Running:    i18n.T("ui.running"),
		NotStarted: i18n.T("ui.not_started"),
		RunHint:    i18n.T("ui.run_hint"),
		Listen:     i18n.T("ui.stat_listen"),
		Requests:   i18n.T("ui.stat_requests"),
		Upstream:   i18n.T("ui.stat_upstream"),
		RecentLogs: i18n.T("ui.recent_logs"),
		Loading:    i18n.T("ui.loading"),
		NoLogs:     i18n.T("ui.no_logs"),
		LogFile:    i18n.T("ui.log_file"),
		ConfigFile: i18n.T("ui.config_file"),
	}
}

type uiData struct {
	Lang      string
	Labels    uiLabels
	Running   bool
	Listen    string
	Upstream  string
	Requests  uint64
	ByClass   map[proxy.Class]uint64
	LogPath   string
	ConfigURL string
}

var uiTemplate = template.Must(template.New("ui").Parse(`<!doctype html>
<html lang="{{.Lang}}"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.Labels.Title}}</title>
<style>
 body{margin:0;font:14px/1.6 system-ui,"Microsoft YaHei",sans-serif;background:#0d0d0d;color:#fff}
 .wrap{max-width:960px;margin:0 auto;padding:32px 24px}
 h1{font-size:20px;margin:0 0 4px}
 .sub{color:#9b9b9b;font-size:13px;margin-bottom:24px}
 .stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:1px;
        background:#3c3c3c;border:1px solid #3c3c3c;border-radius:12px;overflow:hidden;margin-bottom:24px}
 .stat{background:#1a1a1a;padding:16px}
 .stat span{display:block;color:#9b9b9b;font-size:11px}
 .stat strong{display:block;margin-top:6px;font-size:20px}
 .ok{color:#10a37f}.bad{color:#ef4146}.warn{color:#f5a623}
 pre{background:#1a1a1a;border:1px solid #3c3c3c;border-radius:12px;padding:16px;
     font:11.5px/1.6 ui-monospace,Consolas,monospace;max-height:420px;overflow:auto;white-space:pre-wrap}
 .meta{color:#6e6e6e;font:11px/1.8 ui-monospace,Consolas,monospace;margin-top:20px}
</style></head><body><div class="wrap">
<h1>{{.Labels.Title}} <span style="font-size:12px;color:#f5a623">{{.Labels.Readonly}}</span></h1>
<div class="sub">{{.Labels.Subtitle}}</div>
<div class="stats">
  <div class="stat"><span>{{.Labels.Proxy}}</span><strong class="{{if .Running}}ok{{else}}bad{{end}}">{{if .Running}}{{.Labels.Running}}{{else}}{{.Labels.NotStarted}}{{end}}</strong>
    {{if not .Running}}<em style="display:block;margin-top:6px;font-size:11px;color:#9b9b9b;font-style:normal">{{.Labels.RunHint}}</em>{{end}}</div>
  <div class="stat"><span>{{.Labels.Listen}}</span><strong>{{if .Listen}}{{.Listen}}{{else}}—{{end}}</strong></div>
  <div class="stat"><span>{{.Labels.Requests}}</span><strong>{{.Requests}}</strong></div>
  <div class="stat"><span>{{.Labels.Upstream}}</span><strong style="font-size:12px">{{.Upstream}}</strong></div>
</div>
{{if .ByClass}}<div class="stats">{{range $k,$v := .ByClass}}
  <div class="stat"><span>{{$k}}</span><strong>{{$v}}</strong></div>{{end}}</div>{{end}}
<h1 style="font-size:15px;margin:24px 0 10px">{{.Labels.RecentLogs}}</h1>
<pre id="log" data-empty="{{.Labels.NoLogs}}">{{.Labels.Loading}}</pre>
<div class="meta">{{.Labels.LogFile}}: {{.LogPath}}<br>{{.Labels.ConfigFile}}: {{.ConfigURL}}</div>
<script>
async function tick(){
  try{
    const el = document.getElementById('log');
    const r = await fetch('/api/log'); const d = await r.json();
    el.textContent = d.lines.map(l=>l.ts+' '+l.text).join('\n') || el.dataset.empty;
  }catch(e){}
}
tick(); setInterval(tick, 2000);
</script>
</div></body></html>`))
