package popup

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newTest(t *testing.T, idle time.Duration, onSave func(string) (string, error)) *Server {
	t.Helper()
	if onSave == nil {
		onSave = func(string) (string, error) { return "ok", nil }
	}
	s, err := New(Options{Project: "p", Prefill: "</script><script>alert(1)</script>", Idle: idle, OnSave: onSave})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func req(s *Server, method, path, body string, hdr map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Host = fmt.Sprintf("127.0.0.1:%d", s.port)
	for k, v := range hdr {
		if k == "Host" {
			r.Host = v
		} else {
			r.Header.Set(k, v)
		}
	}
	w := httptest.NewRecorder()
	s.guard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/save":
			s.handleSave(w, r)
		case r.URL.Path == "/ping":
			s.handlePing(w, r)
		case r.URL.Path == "/close":
			s.handleClose(w, r)
		default:
			s.handlePage(w, r)
		}
	})).ServeHTTP(w, r)
	return w
}

func TestGuardHostOriginAndHeaders(t *testing.T) {
	s := newTest(t, 0, nil)
	if w := req(s, "GET", "/?t="+s.pageToken, "", map[string]string{"Host": "evil.example:80"}); w.Code != 403 {
		t.Errorf("foreign host: %d", w.Code)
	}
	if w := req(s, "GET", "/?t="+s.pageToken, "", map[string]string{"Origin": "http://evil.example"}); w.Code != 403 {
		t.Errorf("foreign origin: %d", w.Code)
	}
	w := req(s, "GET", "/?t="+s.pageToken, "", nil)
	if w.Code != 200 {
		t.Fatalf("page: %d", w.Code)
	}
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "default-src 'none'") ||
		w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Error("CSP missing or CORS header present")
	}
}

func TestPageTokenSingleUseAndNoScriptBreakout(t *testing.T) {
	s := newTest(t, 0, nil)
	if w := req(s, "GET", "/?t=wrong", "", nil); w.Code != 403 {
		t.Errorf("wrong token: %d", w.Code)
	}
	if w := req(s, "GET", "/favicon.ico", "", nil); w.Code != 404 {
		t.Errorf("favicon must not consume the token: %d", w.Code)
	}
	w := req(s, "GET", "/?t="+s.pageToken, "", nil)
	body := w.Body.String()
	if w.Code != 200 || strings.Contains(body, "</script><script>alert(1)") || !strings.Contains(body, "nonce=\""+s.nonce+"\"") {
		t.Fatalf("page %d, breakout or nonce problem", w.Code)
	}
	if strings.Contains(body, s.pageToken) {
		t.Error("page token must not be embedded in the page")
	}
	if w := req(s, "GET", "/?t="+s.pageToken, "", nil); w.Code != 403 {
		t.Errorf("second load must fail: %d", w.Code)
	}
}

func TestSaveAuthAndDoubleSave(t *testing.T) {
	calls := 0
	s := newTest(t, 0, func(text string) (string, error) { calls++; return "#1 saved", nil })
	if w := req(s, "POST", "/save", `{"text":"x"}`, nil); w.Code != 403 {
		t.Errorf("no token: %d", w.Code)
	}
	if w := req(s, "POST", "/save", `{"text":"x"}`, map[string]string{"X-Pwnlog-Token": s.pageToken}); w.Code != 403 {
		t.Errorf("page token must not authorise writes: %d", w.Code)
	}
	if w := req(s, "GET", "/save", "", map[string]string{"X-Pwnlog-Token": s.apiToken}); w.Code != 405 {
		t.Errorf("GET /save: %d", w.Code)
	}
	h := map[string]string{"X-Pwnlog-Token": s.apiToken}
	if w := req(s, "POST", "/save", `{"text":"x"}`, h); w.Code != 200 {
		t.Fatalf("save: %d %s", w.Code, w.Body.String())
	}
	if w := req(s, "POST", "/save", `{"text":"x"}`, h); w.Code != 409 || calls != 1 {
		t.Errorf("second save: %d calls=%d", w.Code, calls)
	}
	if r := <-s.done; !r.Saved || r.Message != "#1 saved" {
		t.Errorf("result %+v", r)
	}
}

func TestSaveErrorAllowsRetry(t *testing.T) {
	n := 0
	s := newTest(t, 0, func(string) (string, error) {
		n++
		if n == 1 {
			return "", fmt.Errorf("boom")
		}
		return "ok", nil
	})
	h := map[string]string{"X-Pwnlog-Token": s.apiToken}
	if w := req(s, "POST", "/save", `{"text":"x"}`, h); w.Code != 500 {
		t.Fatalf("first: %d", w.Code)
	}
	if w := req(s, "POST", "/save", `{"text":"x"}`, h); w.Code != 200 {
		t.Fatalf("retry: %d", w.Code)
	}
}

func TestIdleTimerResetsOnActivity(t *testing.T) {
	s := newTest(t, 400*time.Millisecond, nil)
	s.Start()
	defer s.Wait()
	time.Sleep(250 * time.Millisecond)
	s.touch()
	time.Sleep(250 * time.Millisecond)
	select {
	case <-s.done:
		t.Fatal("closed although there was activity")
	default:
	}
	select {
	case r := <-s.done:
		if r.Saved {
			t.Fatal("idle must not count as saved")
		}
		s.done <- r
	case <-time.After(2 * time.Second):
		t.Fatal("idle timeout never fired")
	}
}

func TestFullHTTPFlowDeliversResponseBeforeShutdown(t *testing.T) {
	s := newTest(t, 0, func(text string) (string, error) { return "saved:" + text, nil })
	s.Start()
	resp, err := http.Get(s.URL())
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("get: %v", err)
	}
	resp.Body.Close()
	hreq, _ := http.NewRequest("POST", fmt.Sprintf("http://127.0.0.1:%d/save", s.port), strings.NewReader(`{"text":"hi"}`))
	hreq.Header.Set("X-Pwnlog-Token", s.apiToken)
	go func() {
		r := s.Wait()
		if !r.Saved {
			t.Errorf("result %+v", r)
		}
	}()
	resp, err = http.DefaultClient.Do(hreq)
	if err != nil {
		t.Fatalf("response lost: %v", err)
	}
	b, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(b), "saved:hi") {
		t.Fatalf("body %s", b)
	}
}
