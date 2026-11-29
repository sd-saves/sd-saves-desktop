package drive

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
)

// mockBrowser substitui openBrowserFn e envia a URL para um canal.
func mockBrowser(t *testing.T) <-chan string {
	t.Helper()
	ch := make(chan string, 1)
	orig := openBrowserFn
	openBrowserFn = func(u string) { ch <- u }
	t.Cleanup(func() { openBrowserFn = orig })
	return ch
}

// suppressBrowser substitui openBrowserFn por uma função no-op.
func suppressBrowser(t *testing.T) {
	t.Helper()
	orig := openBrowserFn
	openBrowserFn = func(string) {}
	t.Cleanup(func() { openBrowserFn = orig })
}

// fakeTokenServer sobe um servidor HTTP fake para simular o endpoint de token OAuth.
func fakeTokenServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv
}

// fakeOAuthConfig retorna um oauth2.Config apontando para o tokenURL informado.
func fakeOAuthConfig(tokenURL string) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     "test-client-id",
		ClientSecret: "test-secret",
		Scopes:       []string{"https://www.googleapis.com/auth/drive"},
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://example.com/auth",
			TokenURL: tokenURL,
		},
	}
}

type loginFlowResult struct {
	tok *oauth2.Token
	err error
}

// runLoginFlow executa loginFlow em background, aguarda a URL do browser,
// dispara o callback OAuth e retorna o resultado.
func runLoginFlow(t *testing.T, ctx context.Context, config *oauth2.Config, urlCh <-chan string) loginFlowResult {
	t.Helper()
	resultCh := make(chan loginFlowResult, 1)
	go func() {
		tok, err := loginFlow(ctx, config)
		resultCh <- loginFlowResult{tok, err}
	}()

	select {
	case authURL := <-urlCh:
		makeLoginFlowCallback(t, authURL)
	case <-time.After(5 * time.Second):
		t.Fatal("timeout esperando pela URL de autorização")
	}

	return <-resultCh
}

// hitCallbackServer dispara uma requisição GET ao callbackServer em background.
func hitCallbackServer(cb *callbackServer, state, query string) {
	go func() {
		resp, err := http.Get(cb.RedirectURL + "?state=" + state + query)
		if err == nil {
			resp.Body.Close()
		}
	}()
}

// --- parseCallback ---

func TestParseCallback_Success(t *testing.T) {
	q := url.Values{"code": {"mycode123"}}
	res := parseCallback(q)
	assert.NoError(t, res.err)
	assert.Equal(t, "mycode123", res.code)
}

func TestParseCallback_ErrorParam(t *testing.T) {
	q := url.Values{"error": {"access_denied"}}
	res := parseCallback(q)
	assert.Error(t, res.err)
	assert.Contains(t, res.err.Error(), "access_denied")
	assert.Empty(t, res.code)
}

func TestParseCallback_NoCode(t *testing.T) {
	q := url.Values{}
	res := parseCallback(q)
	assert.Error(t, res.err)
	assert.Empty(t, res.code)
}

func TestParseCallback_ErrorTakesPrecedenceOverCode(t *testing.T) {
	q := url.Values{"error": {"denied"}, "code": {"ignored"}}
	res := parseCallback(q)
	assert.Error(t, res.err)
}

// --- callbackHandler ---

func TestCallbackHandler_ValidState_ReturnsOK(t *testing.T) {
	state := "test-state"
	results := make(chan callbackResult, 1)
	handler := callbackHandler(state, results)

	req := httptest.NewRequest(http.MethodGet, "/callback?state=test-state&code=abc123", nil)
	w := httptest.NewRecorder()

	handler(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	select {
	case res := <-results:
		assert.NoError(t, res.err)
		assert.Equal(t, "abc123", res.code)
	default:
		t.Fatal("nenhum resultado enviado ao canal")
	}
}

func TestCallbackHandler_InvalidState_Returns400(t *testing.T) {
	state := "correct-state"
	results := make(chan callbackResult, 1)
	handler := callbackHandler(state, results)

	req := httptest.NewRequest(http.MethodGet, "/callback?state=wrong-state&code=abc123", nil)
	w := httptest.NewRecorder()

	handler(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	select {
	case <-results:
		t.Fatal("resultado inesperado para state inválido")
	default:
	}
}

func TestCallbackHandler_ErrorParam_Returns400(t *testing.T) {
	state := "test-state"
	results := make(chan callbackResult, 1)
	handler := callbackHandler(state, results)

	req := httptest.NewRequest(http.MethodGet, "/callback?state=test-state&error=access_denied", nil)
	w := httptest.NewRecorder()

	handler(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	select {
	case res := <-results:
		assert.Error(t, res.err)
		assert.Empty(t, res.code)
	default:
		t.Fatal("nenhum resultado enviado ao canal")
	}
}

func TestCallbackHandler_OnlyFiresOnce(t *testing.T) {
	state := "test-state"
	results := make(chan callbackResult, 2)
	handler := callbackHandler(state, results)

	req := httptest.NewRequest(http.MethodGet, "/callback?state=test-state&code=abc", nil)

	handler(httptest.NewRecorder(), req)
	handler(httptest.NewRecorder(), req)

	close(results)

	count := 0
	for range results {
		count++
	}
	assert.Equal(t, 1, count, "handler deve enviar resultado apenas uma vez")
}

// --- callbackServer.Wait ---

func TestCallbackServer_Wait_ReceivesCode(t *testing.T) {
	results := make(chan callbackResult, 1)
	srv := &callbackServer{results: results}

	go func() { results <- callbackResult{code: "mycode"} }()

	code, err := srv.Wait(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "mycode", code)
}

func TestCallbackServer_Wait_ReceivesError(t *testing.T) {
	results := make(chan callbackResult, 1)
	srv := &callbackServer{results: results}

	go func() { results <- callbackResult{err: assert.AnError} }()

	_, err := srv.Wait(context.Background())
	assert.Error(t, err)
}

func TestCallbackServer_Wait_ContextCancelled(t *testing.T) {
	results := make(chan callbackResult)
	srv := &callbackServer{results: results}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	_, err := srv.Wait(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "aguardando login")
}

// --- callbackServer.Close ---

func TestCallbackServer_Close(t *testing.T) {
	cb, err := startCallbackServer("some-state")
	require.NoError(t, err)

	assert.NotPanics(t, func() { cb.Close() })

	_, err = http.Get(cb.RedirectURL)
	assert.Error(t, err)
}

// --- startCallbackServer (integração) ---

func TestStartCallbackServer_BindsPort(t *testing.T) {
	cb, err := startCallbackServer("some-state")
	require.NoError(t, err)
	defer cb.Close()

	assert.Contains(t, cb.RedirectURL, "http://127.0.0.1:")
	assert.Contains(t, cb.RedirectURL, "/callback")
}

func TestStartCallbackServer_RoundTrip(t *testing.T) {
	state := "roundtrip-state"
	cb, err := startCallbackServer(state)
	require.NoError(t, err)
	defer cb.Close()

	hitCallbackServer(cb, state, "&code=roundtrip-code")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	code, err := cb.Wait(ctx)
	require.NoError(t, err)
	assert.Equal(t, "roundtrip-code", code)
}

func TestStartCallbackServer_RoundTrip_ErrorResponse(t *testing.T) {
	state := "err-state"
	cb, err := startCallbackServer(state)
	require.NoError(t, err)
	defer cb.Close()

	hitCallbackServer(cb, state, "&error=access_denied")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = cb.Wait(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "access_denied")
}

// --- openBrowser ---

func TestOpenBrowser_DoesNotPanic(t *testing.T) {
	// Cria um xdg-open fake que sai imediatamente sem abrir o browser real
	fakeDir := t.TempDir()
	fakeXdg := filepath.Join(fakeDir, "xdg-open")
	require.NoError(t, os.WriteFile(fakeXdg, []byte("#!/bin/sh\nexit 0\n"), 0o755))
	t.Setenv("PATH", fakeDir+":"+os.Getenv("PATH")) // NOSONAR - PATH controlado por t.TempDir() em ambiente de teste isolado

	// Suprime a linha impressa por fmt.Println dentro de openBrowser
	origStdout := os.Stdout
	_, pw, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = pw
	t.Cleanup(func() {
		os.Stdout = origStdout
		pw.Close()
	})

	assert.NotPanics(t, func() {
		openBrowser("https://example.com/auth?code=test")
	})
}

func TestOpenBrowser_XdgOpenNotFound_DoesNotPanic(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // NOSONAR - diretório vazio: xdg-open não existe, cobre o branch LookPath err != nil

	assert.NotPanics(t, func() {
		openBrowser("https://example.com/auth?code=test")
	})
}

// --- loginFlow ---

// makeLoginFlowCallback faz o callback OAuth para o redirectURI extraído da authURL.
func makeLoginFlowCallback(t *testing.T, authURL string) {
	t.Helper()

	parsed, err := url.Parse(authURL)
	require.NoError(t, err)

	redirectURI := parsed.Query().Get("redirect_uri")
	state := parsed.Query().Get("state")
	require.NotEmpty(t, redirectURI, "redirect_uri não encontrado na URL de autorização")

	callbackURL := redirectURI + "?state=" + url.QueryEscape(state) + "&code=test-code"
	resp, err := http.Get(callbackURL)
	require.NoError(t, err)
	resp.Body.Close()
}

func TestLoginFlow_Success(t *testing.T) {
	srv := fakeTokenServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"access_token":"test-access","token_type":"Bearer","refresh_token":"test-refresh","expires_in":3600}`)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	res := runLoginFlow(t, ctx, fakeOAuthConfig(srv.URL), mockBrowser(t))
	require.NoError(t, res.err)
	assert.Equal(t, "test-access", res.tok.AccessToken)
	assert.Equal(t, "test-refresh", res.tok.RefreshToken)
}

func TestLoginFlow_ExchangeError(t *testing.T) {
	srv := fakeTokenServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	res := runLoginFlow(t, ctx, fakeOAuthConfig(srv.URL), mockBrowser(t))
	assert.Error(t, res.err, "Exchange deve falhar com token server retornando 400")
}

func TestLoginFlow_ContextCancelled(t *testing.T) {
	suppressBrowser(t)

	config := &oauth2.Config{
		ClientID:     "test-client-id",
		ClientSecret: "test-secret",
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://example.com/auth",
			TokenURL: "https://example.com/token",
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := loginFlow(ctx, config)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "aguardando login")
}
