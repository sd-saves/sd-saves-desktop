package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"sync"
	"time"

	"sd-saves/internal/locale"

	"golang.org/x/oauth2"
)

const loginTimeout = 5 * time.Minute

// openBrowserFn can be replaced in tests to suppress browser opening.
var openBrowserFn = openBrowser

func loginFlow(ctx context.Context, config *oauth2.Config) (*oauth2.Token, error) {

	ctx, cancel := context.WithTimeout(ctx, loginTimeout)
	defer cancel()

	state := rand.Text()

	cb, err := startCallbackServer(state)
	if err != nil {
		slog.ErrorContext(ctx, locale.T("login_server_start_error"), "err", err)
		return nil, err
	}

	defer cb.Close()

	cfg := *config
	cfg.RedirectURL = cb.RedirectURL
	verifier := oauth2.GenerateVerifier()

	slog.InfoContext(ctx, locale.T("login_opening_browser"))
	openBrowserFn(
		cfg.AuthCodeURL(
			state,
			oauth2.AccessTypeOffline,
			oauth2.ApprovalForce,
			oauth2.S256ChallengeOption(verifier)))

	slog.InfoContext(ctx, locale.T("login_waiting_callback"))
	code, err := cb.Wait(ctx)
	if err != nil {
		slog.ErrorContext(ctx, locale.T("login_callback_wait_error"), "err", err)
		return nil, err
	}

	slog.InfoContext(ctx, locale.T("login_callback_received"))
	tok, err := cfg.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		slog.ErrorContext(ctx, locale.T("login_exchange_error"), "err", err)
		return nil, err
	}
	return tok, nil
}

func openBrowser(codeURL string) {
	fmt.Println(locale.T("open_browser_link", map[string]any{"URL": codeURL}))
	xdgOpen, err := exec.LookPath("xdg-open")
	if err != nil {
		slog.Warn(locale.T("login_xdg_open_not_found"))
		return
	}
	cmd := exec.Command(xdgOpen, codeURL)
	if cmd.Start() == nil {
		go func() { _ = cmd.Wait() }()
	}
}

type callbackResult struct {
	code string
	err  error
}

type callbackServer struct {
	RedirectURL string
	srv         *http.Server
	results     <-chan callbackResult
}

func (s *callbackServer) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = s.srv.Shutdown(ctx)
}

func (s *callbackServer) Wait(ctx context.Context) (string, error) {
	select {
	case res := <-s.results:
		return res.code, res.err
	case <-ctx.Done():
		slog.WarnContext(ctx, locale.T("login_callback_timeout"), "err", ctx.Err())
		return "", fmt.Errorf("waiting for login: %w", ctx.Err())
	}
}

func startCallbackServer(state string) (*callbackServer, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")

	if err != nil {
		slog.Error(locale.T("login_net_listen_error"), "err", err)
		return nil, err
	}

	results := make(chan callbackResult, 1)
	mux := http.NewServeMux()
	mux.Handle("/callback", callbackHandler(state, results))

	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}

	go func() { _ = srv.Serve(ln) }()

	port := ln.Addr().(*net.TCPAddr).Port
	slog.Info(locale.T("login_server_listening"), "port", port)
	return &callbackServer{
		RedirectURL: fmt.Sprintf("http://127.0.0.1:%d/callback", port),
		srv:         srv,
		results:     results,
	}, nil
}

func callbackHandler(state string, results chan<- callbackResult) http.HandlerFunc {
	var once sync.Once
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("state") != state {
			http.Error(w, "invalid state", http.StatusBadRequest)
			return
		}

		res := parseCallback(q)

		if res.err != nil {
			slog.Warn(locale.T("login_callback_error"), "err", res.err)
			http.Error(w, res.err.Error(), http.StatusBadRequest)
		} else {
			slog.Info(locale.T("login_callback_successful"))
			_, _ = fmt.Fprintln(w, locale.T("login_complete"))
		}

		once.Do(func() { results <- res })
	}
}

func parseCallback(q url.Values) callbackResult {
	switch {
	case q.Get("error") != "":
		return callbackResult{err: fmt.Errorf("authorization denied: %s", q.Get("error"))}
	case q.Get("code") == "":
		return callbackResult{err: errors.New("callback missing code")}
	default:
		return callbackResult{code: q.Get("code")}
	}
}
