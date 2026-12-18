// Package webui provides a local graphical interface. It listens on 127.0.0.1 only and protects its API with a random token.
package webui

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/xuemian168/domain-scanner/internal/generator"
	"github.com/xuemian168/domain-scanner/internal/scanner"
)

//go:embed static
var staticFiles embed.FS

const (
	maxBodyBytes   = 8 << 20 // upload limit for dictionary files (8 MiB)
	previewSamples = 12
	previewBudget  = 250 * time.Millisecond
	pushInterval   = 500 * time.Millisecond
)

// Options configures the Web UI server.
type Options struct {
	Addr    string // e.g. 127.0.0.1:0
	Version string
	Checker scanner.Checker
}

// Server is the HTTP server for the Web UI.
type Server struct {
	opts  Options
	token string
	jobs  *jobManager
	port  string
}

// New creates a Server.
func New(opts Options) (*Server, error) {
	if opts.Checker == nil {
		return nil, errors.New("checker is required")
	}
	token, err := randomToken()
	if err != nil {
		return nil, err
	}
	return &Server{opts: opts, token: token, jobs: newJobManager(opts.Checker)}, nil
}

// Listen binds a port and returns the access URL containing the token.
func (s *Server) Listen() (net.Listener, string, error) {
	host, _, err := net.SplitHostPort(s.opts.Addr)
	if err != nil {
		return nil, "", fmt.Errorf("invalid address %q: %w", s.opts.Addr, err)
	}
	if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return nil, "", fmt.Errorf("refusing to listen on non-loopback address %q", host)
	}
	ln, err := net.Listen("tcp", s.opts.Addr)
	if err != nil {
		return nil, "", fmt.Errorf("failed to listen on %s: %w", s.opts.Addr, err)
	}
	_, s.port, _ = net.SplitHostPort(ln.Addr().String())
	url := fmt.Sprintf("http://127.0.0.1:%s/#t=%s", s.port, s.token)
	return ln, url, nil
}

// Serve serves requests on ln. When ctx is canceled it stops the running scan and shuts the server down.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	srv := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		s.jobs.stop()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// Handler returns the router wrapped in the security middleware.
func (s *Server) Handler() http.Handler {
	static, _ := fs.Sub(staticFiles, "static")
	api := http.NewServeMux()
	api.HandleFunc("GET /api/meta", s.handleMeta)
	api.HandleFunc("POST /api/estimate", s.handleEstimate)
	api.HandleFunc("POST /api/scan", s.handleStart)
	api.HandleFunc("POST /api/scan/stop", s.handleStop)
	api.HandleFunc("GET /api/scan/events", s.handleEvents)
	api.HandleFunc("GET /api/scan/export", s.handleExport)

	mux := http.NewServeMux()
	mux.Handle("/api/", s.requireToken(api))
	mux.Handle("/", http.FileServerFS(static))
	return s.checkHost(securityHeaders(mux))
}

// checkHost rejects non-local Host headers to defend against DNS rebinding.
func (s *Server) checkHost(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, port, err := net.SplitHostPort(r.Host)
		if err != nil || (s.port != "" && port != s.port) ||
			(host != "127.0.0.1" && host != "localhost" && host != "::1") {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requireToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get("X-Token")
		if got == "" {
			got = r.URL.Query().Get("t") // EventSource and download links cannot set request headers
		}
		if subtle.ConstantTimeCompare([]byte(got), []byte(s.token)) != 1 {
			writeError(w, http.StatusUnauthorized, "invalid or missing token — reopen the link printed in the terminal")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'")
		next.ServeHTTP(w, r)
	})
}

type meta struct {
	Version    string         `json:"version"`
	Defaults   scanner.Config `json:"defaults"`
	MaxWorkers int            `json:"maxWorkers"`
	MaxLength  int            `json:"maxLength"`
}

func (s *Server) handleMeta(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, meta{
		Version:    s.opts.Version,
		Defaults:   scanner.DefaultConfig(),
		MaxWorkers: scanner.MaxWorkers,
		MaxLength:  scanner.MaxLength,
	})
}

// scanRequest is the configuration submitted by the frontend; Dict holds the text content of the dictionary file.
type scanRequest struct {
	Config scanner.Config `json:"config"`
	Dict   string         `json:"dict"`
}

func decodeConfig(w http.ResponseWriter, r *http.Request) (scanner.Config, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	var req scanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return scanner.Config{}, fmt.Errorf("invalid request: %w", err)
	}
	cfg := req.Config
	if cfg.DictName != "" || req.Dict != "" {
		words, err := generator.ParseDictionary(strings.NewReader(req.Dict))
		if err != nil {
			return cfg, err
		}
		cfg.Words = words
	}
	cfg = cfg.Normalized()
	return cfg, cfg.Validate()
}

type estimateResponse struct {
	scanner.Estimate
	Samples   []string `json:"samples"`
	Matched   int64    `json:"matched"`
	Scanned   int64    `json:"scanned"`
	Exhausted bool     `json:"exhausted"`
}

func (s *Server) handleEstimate(w http.ResponseWriter, r *http.Request) {
	cfg, err := decodeConfig(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := scanner.Preview(cfg, previewSamples, previewBudget)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, estimateResponse{
		Estimate:  scanner.EstimateScan(cfg),
		Samples:   res.Samples,
		Matched:   res.Matched,
		Scanned:   res.Scanned,
		Exhausted: res.Exhausted,
	})
}

func (s *Server) handleStart(w http.ResponseWriter, r *http.Request) {
	cfg, err := decodeConfig(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	id, err := s.jobs.start(cfg)
	if errors.Is(err, errBusy) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"id": id})
}

func (s *Server) handleStop(w http.ResponseWriter, _ *http.Request) {
	s.jobs.stop()
	w.WriteHeader(http.StatusNoContent)
}

// handleEvents pushes progress over SSE. Each connection first receives the full list (reset), then increments.
func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")

	var cur cursor
	ticker := time.NewTicker(pushInterval)
	defer ticker.Stop()
	for {
		ev := s.jobs.update(&cur)
		data, err := json.Marshal(ev)
		if err != nil {
			return
		}
		if _, err := fmt.Fprintf(w, "data: %s\n\n", data); err != nil {
			return
		}
		flusher.Flush()

		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("type")
	if kind != "available" && kind != "registered" && kind != "expiring" {
		writeError(w, http.StatusBadRequest, "type must be available, registered or expiring")
		return
	}
	name, lines, ok := s.jobs.export(kind)
	if !ok {
		writeError(w, http.StatusNotFound, "no scan results yet")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	for _, l := range lines {
		fmt.Fprintln(w, l)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func randomToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}
	return hex.EncodeToString(b), nil
}
