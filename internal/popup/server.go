// Package popup serves the one-page quick-capture window on loopback only.
package popup

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

//go:embed page.html
var pageFS embed.FS

// Options configures one popup run.
type Options struct {
	Project  string
	Prefill  string
	ClipKind string // "", "image" or "files"
	Idle     time.Duration
	OnSave   func(text string) (string, error)
}

// Result says how the popup ended.
type Result struct {
	Saved   bool
	Message string
	Err     error
}

// Server is a single-use loopback HTTP server.
type Server struct {
	opts      Options
	pageToken string // in the URL, valid for one page load
	apiToken  string // embedded in the page, needed by every POST
	nonce     string
	ln        net.Listener
	port      int
	srv       *http.Server
	done      chan Result
	once      sync.Once

	mu         sync.Mutex
	saved      bool
	pageServed bool
	idle       *time.Timer
}

func randHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// New binds 127.0.0.1 on a random port.
func New(opts Options) (*Server, error) {
	if opts.OnSave == nil {
		return nil, errors.New("popup: OnSave is nil")
	}
	if opts.Idle <= 0 {
		opts.Idle = 60 * time.Second
	}
	s := &Server{opts: opts, done: make(chan Result, 1)}
	var err error
	for _, p := range []*string{&s.pageToken, &s.apiToken, &s.nonce} {
		if *p, err = randHex(16); err != nil {
			return nil, err
		}
	}
	if s.ln, err = net.Listen("tcp", "127.0.0.1:0"); err != nil {
		return nil, err
	}
	s.port = s.ln.Addr().(*net.TCPAddr).Port
	return s, nil
}

// URL is the address to open (contains the one-time page token).
func (s *Server) URL() string {
	return fmt.Sprintf("http://127.0.0.1:%d/?t=%s", s.port, s.pageToken)
}

// Start begins serving and arms the idle timer.
func (s *Server) Start() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handlePage)
	mux.HandleFunc("/save", s.handleSave)
	mux.HandleFunc("/ping", s.handlePing)
	mux.HandleFunc("/close", s.handleClose)
	s.srv = &http.Server{
		Handler:           s.guard(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	s.idle = time.AfterFunc(s.opts.Idle, func() { s.finish(Result{}) })
	go func() {
		if err := s.srv.Serve(s.ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.finish(Result{Err: err})
		}
	}()
}

// Wait blocks until saved, closed or idle, then shuts down gracefully so an
// in-flight response is delivered before the process exits.
func (s *Server) Wait() Result {
	r := <-s.done
	if s.idle != nil {
		s.idle.Stop()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	s.srv.Shutdown(ctx)
	return r
}

func (s *Server) finish(r Result) { s.once.Do(func() { s.done <- r }) }

// touch resets the idle timer; any authorised activity counts.
func (s *Server) touch() {
	if s.idle != nil {
		s.idle.Reset(s.opts.Idle)
	}
}

// Run starts the server, opens the browser and waits.
func Run(opts Options) Result {
	s, err := New(opts)
	if err != nil {
		return Result{Err: err}
	}
	s.Start()
	openBrowser(s.URL())
	return s.Wait()
}

func tokenOK(got, want string) bool {
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

// guard enforces loopback Host/Origin (DNS-rebinding and cross-site defence)
// and sets restrictive headers. No CORS headers are ever sent.
func (s *Server) guard(next http.Handler) http.Handler {
	host := fmt.Sprintf("127.0.0.1:%d", s.port)
	csp := "default-src 'none'; script-src 'nonce-" + s.nonce + "'; style-src 'nonce-" + s.nonce +
		"'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if o := r.Header.Get("Origin"); o != "" && o != "http://"+host {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Frame-Options", "DENY")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handlePage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	ok := tokenOK(r.URL.Query().Get("t"), s.pageToken) && !s.pageServed
	if ok {
		s.pageServed = true
	}
	s.mu.Unlock()
	if !ok {
		http.Error(w, "forbidden (the page link is single-use; run pwnlog quick again)", http.StatusForbidden)
		return
	}
	s.touch()
	raw, err := pageFS.ReadFile("page.html")
	if err != nil {
		http.Error(w, "page missing", http.StatusInternalServerError)
		return
	}
	cfg, _ := json.Marshal(map[string]string{ // json.Marshal escapes < > & so </script> cannot break out
		"token": s.apiToken, "project": s.opts.Project, "prefill": s.opts.Prefill, "clipKind": s.opts.ClipKind,
	})
	page := strings.ReplaceAll(string(raw), "__NONCE__", s.nonce)
	page = strings.Replace(page, "<head>",
		`<head><script nonce="`+s.nonce+`">window.__PWNLOG__=`+string(cfg)+`;</script>`, 1)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(page))
}

// authPost checks method and API token for the POST endpoints.
func (s *Server) authPost(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return false
	}
	if !tokenOK(r.Header.Get("X-Pwnlog-Token"), s.apiToken) {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "bad token"})
		return false
	}
	s.touch()
	return true
}

func (s *Server) handlePing(w http.ResponseWriter, r *http.Request) {
	if s.authPost(w, r) {
		w.WriteHeader(http.StatusNoContent)
	}
}

func (s *Server) handleClose(w http.ResponseWriter, r *http.Request) {
	if s.authPost(w, r) {
		w.WriteHeader(http.StatusNoContent)
		s.finish(Result{})
	}
}

func (s *Server) handleSave(w http.ResponseWriter, r *http.Request) {
	if !s.authPost(w, r) {
		return
	}
	var req struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad request"})
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.saved {
		writeJSON(w, http.StatusConflict, map[string]any{"error": "already saved"})
		return
	}
	msg, err := s.opts.OnSave(req.Text)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	s.saved = true
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": msg})
	s.finish(Result{Saved: true, Message: msg})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
