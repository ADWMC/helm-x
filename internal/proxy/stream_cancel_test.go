package proxy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// scriptedBody 按顺序吐出若干块，然后返回指定错误。
type scriptedBody struct {
	chunks [][]byte
	err    error
	i      int
}

func (b *scriptedBody) Read(p []byte) (int, error) {
	if b.i < len(b.chunks) {
		n := copy(p, b.chunks[b.i])
		b.i++
		return n, nil
	}
	return 0, b.err
}
func (b *scriptedBody) Close() error { return nil }

func pumpWithBody(t *testing.T, body *scriptedBody, ctx context.Context, rec *RequestRecord) {
	t.Helper()
	e, _ := newTestEngine(t, &scriptedUpstream{}, &testConfig{tamper: &stubTamper{}})
	resp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
		Body:       body,
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
	e.pumpStream(ctx, w, r, resp, nil, true, rec)
}

// ★ issue #9：收到 response.completed 后客户端正常关连接，不能判成 UpstreamFailed。
func TestClientGoneAfterDoneIsHealthy(t *testing.T) {
	body := &scriptedBody{
		chunks: [][]byte{[]byte("event: response.completed\n" +
			"data: {\"type\":\"response.completed\"}\n\n")},
		err: context.Canceled,
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 模拟 codex 收完流后退出，r.Context() 被取消

	rec := &RequestRecord{ID: "req_done", Path: "/v1/responses"}
	pumpWithBody(t, body, ctx, rec)

	if rec.Class != ClassHealthy {
		t.Errorf("class = %s, want Healthy（收尾后客户端断开），note=%s", rec.Class, rec.Note)
	}
}

// ★ issue #9：流未收尾就断开，记 ClientGone，而不是上游失败。
func TestClientGoneMidStreamIsClientGone(t *testing.T) {
	body := &scriptedBody{
		chunks: [][]byte{[]byte("event: response.output_text.delta\n" +
			"data: {\"type\":\"response.output_text.delta\",\"delta\":\"部分内容\"}\n\n")},
		err: context.Canceled,
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	rec := &RequestRecord{ID: "req_mid", Path: "/v1/responses"}
	pumpWithBody(t, body, ctx, rec)

	if rec.Class != ClassClientGone {
		t.Errorf("class = %s, want ClientGone，note=%s", rec.Class, rec.Note)
	}
	if strings.Contains(rec.Note, "上游") || strings.Contains(rec.Note, "upstream") {
		t.Errorf("note 方向反了：%q", rec.Note)
	}
}

// ★ issue #9 附带观察：透传路径（请求体不可解析）遇到非 2xx 不能记 Healthy。
func TestPassthroughNon2xxIsUpstreamFailed(t *testing.T) {
	up := &scriptedUpstream{responses: []stubResponse{{
		status: http.StatusNotFound,
		ct:     "application/json",
		body:   `{"error":"not found"}`,
	}}}
	e, _ := newTestEngine(t, up, &testConfig{})

	rec, _ := doRequest(t, e, "not-json") // 解析失败 → canTransform=false 的透传路径

	if rec.Class != ClassUpstreamFailed {
		t.Errorf("class = %s, want UpstreamFailed（上游 404 不是 Healthy）", rec.Class)
	}
}

// 对照：透传路径的 2xx 仍是 Healthy。
func TestPassthrough2xxIsHealthy(t *testing.T) {
	up := &scriptedUpstream{responses: []stubResponse{{
		status: http.StatusOK, ct: "application/json", body: `{"ok":true}`,
	}}}
	e, _ := newTestEngine(t, up, &testConfig{})

	rec, _ := doRequest(t, e, "not-json")
	if rec.Class != ClassHealthy {
		t.Errorf("class = %s, want Healthy", rec.Class)
	}
}
