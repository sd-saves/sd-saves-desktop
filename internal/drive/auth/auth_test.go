package drive

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
)

// mockTokenSource implementa oauth2.TokenSource para testes.
type mockTokenSource struct {
	token *oauth2.Token
	err   error
}

func (m *mockTokenSource) Token() (*oauth2.Token, error) {
	return m.token, m.err
}

// fakeCredentials é um credentials.json de app instalado válido para testes.
const fakeCredentials = `{"installed":{"client_id":"test.apps.googleusercontent.com","project_id":"test","auth_uri":"https://accounts.google.com/o/oauth2/auth","token_uri":"https://oauth2.googleapis.com/token","client_secret":"test-secret","redirect_uris":["urn:ietf:wg:oauth:2.0:oob","http://localhost"]}}`

// --- loadToken ---

func TestLoadToken_Success(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "token.json")

	tok := &oauth2.Token{AccessToken: "access123", RefreshToken: "refresh456"}
	require.NoError(t, saveToken(path, tok))

	got, err := loadToken(path)
	require.NoError(t, err)
	assert.Equal(t, tok.AccessToken, got.AccessToken)
	assert.Equal(t, tok.RefreshToken, got.RefreshToken)
}

func TestLoadToken_FileNotFound(t *testing.T) {
	_, err := loadToken("/nonexistent/path/token.json")
	assert.Error(t, err)
}

func TestLoadToken_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "token.json")
	require.NoError(t, os.WriteFile(path, []byte("not valid json {{"), 0o600))

	_, err := loadToken(path)
	assert.Error(t, err)
}

// --- saveToken ---

func TestSaveToken_Success(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "token.json")

	tok := &oauth2.Token{AccessToken: "myaccess", RefreshToken: "myrefresh"}

	err := saveToken(path, tok)
	require.NoError(t, err)

	// Arquivo principal deve existir
	_, err = os.Stat(path)
	require.NoError(t, err)

	// Arquivo .tmp não deve existir após rename
	_, err = os.Stat(path + ".tmp")
	assert.True(t, os.IsNotExist(err))

	// Conteúdo deve ser legível
	got, err := loadToken(path)
	require.NoError(t, err)
	assert.Equal(t, tok.AccessToken, got.AccessToken)
	assert.Equal(t, tok.RefreshToken, got.RefreshToken)
}

func TestSaveToken_InvalidDir(t *testing.T) {
	err := saveToken("/nonexistent/dir/token.json", &oauth2.Token{})
	assert.Error(t, err)
}

func TestSaveToken_ContentIsValidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "token.json")

	tok := &oauth2.Token{AccessToken: "abc", RefreshToken: "def", TokenType: "Bearer"}
	require.NoError(t, saveToken(path, tok))

	b, err := os.ReadFile(path)
	require.NoError(t, err)

	var parsed oauth2.Token
	require.NoError(t, json.Unmarshal(b, &parsed))
	assert.Equal(t, tok.AccessToken, parsed.AccessToken)
}

// --- savingTokenSource ---

func TestSavingTokenSource_Token_NilLast_SavesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "token.json")

	tok := &oauth2.Token{AccessToken: "new", RefreshToken: "ref"}
	ts := &savingTokenSource{
		base: &mockTokenSource{token: tok},
		path: path,
		last: nil,
	}

	got, err := ts.Token()
	require.NoError(t, err)
	assert.Equal(t, "new", got.AccessToken)

	// Deve ter salvo o arquivo
	saved, err := loadToken(path)
	require.NoError(t, err)
	assert.Equal(t, "new", saved.AccessToken)
}

func TestSavingTokenSource_Token_NewAccessToken_SavesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "token.json")

	oldTok := &oauth2.Token{AccessToken: "old", RefreshToken: "ref"}
	newTok := &oauth2.Token{AccessToken: "new", RefreshToken: "ref"}

	ts := &savingTokenSource{
		base: &mockTokenSource{token: newTok},
		path: path,
		last: oldTok,
	}

	got, err := ts.Token()
	require.NoError(t, err)
	assert.Equal(t, "new", got.AccessToken)

	saved, err := loadToken(path)
	require.NoError(t, err)
	assert.Equal(t, "new", saved.AccessToken)
}

func TestSavingTokenSource_Token_SameAccessToken_DoesNotSave(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "token.json")

	tok := &oauth2.Token{AccessToken: "same", RefreshToken: "ref"}
	require.NoError(t, saveToken(path, tok))

	originalContent, err := os.ReadFile(path)
	require.NoError(t, err)

	ts := &savingTokenSource{
		base: &mockTokenSource{token: tok},
		path: path,
		last: tok,
	}

	got, err := ts.Token()
	require.NoError(t, err)
	assert.Equal(t, "same", got.AccessToken)

	// Arquivo não deve ter sido reescrito
	currentContent, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, originalContent, currentContent)
}

func TestSavingTokenSource_Token_BaseError_Propagates(t *testing.T) {
	ts := &savingTokenSource{
		base: &mockTokenSource{err: errors.New("token refresh failed")},
		path: "/tmp/irrelevant.json",
		last: nil,
	}

	_, err := ts.Token()
	assert.ErrorContains(t, err, "token refresh failed")
}

func TestSavingTokenSource_Token_ConcurrentSafe(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "token.json")

	tok := &oauth2.Token{AccessToken: "concurrent", RefreshToken: "ref"}
	ts := &savingTokenSource{
		base: &mockTokenSource{token: tok},
		path: path,
		last: nil,
	}

	done := make(chan error, 5)
	for range 5 {
		go func() {
			_, err := ts.Token()
			done <- err
		}()
	}

	for range 5 {
		assert.NoError(t, <-done)
	}
}

// --- configDir ---

func TestConfigDir_ReturnsPathWithAppName(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	dir, err := configDir()
	require.NoError(t, err)
	assert.True(t, strings.HasSuffix(dir, appName))

	// Diretório deve ter sido criado
	info, err := os.Stat(dir)
	require.NoError(t, err)
	assert.True(t, info.IsDir())
}

// --- getConfig ---

func TestGetConfig_Success(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, credentialsFile)
	require.NoError(t, os.WriteFile(path, []byte(fakeCredentials), 0o600))

	cfg, err := getConfig(path)
	require.NoError(t, err)
	assert.Equal(t, "test.apps.googleusercontent.com", cfg.ClientID)
}

func TestGetConfig_FileNotFound(t *testing.T) {
	_, err := getConfig("/nonexistent/credentials.json")
	assert.Error(t, err)
}

func TestGetConfig_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, credentialsFile)
	require.NoError(t, os.WriteFile(path, []byte("not json"), 0o600))

	_, err := getConfig(path)
	assert.Error(t, err)
}

// --- GetClient ---

func TestGetClient_WithValidToken(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	appDir := filepath.Join(tmp, appName)
	require.NoError(t, os.MkdirAll(appDir, 0o700))

	require.NoError(t, os.WriteFile(
		filepath.Join(appDir, credentialsFile),
		[]byte(fakeCredentials),
		0o600,
	))

	tok := &oauth2.Token{
		AccessToken:  "access",
		RefreshToken: "refresh",
		TokenType:    "Bearer",
		Expiry:       time.Now().Add(time.Hour),
	}
	require.NoError(t, saveToken(filepath.Join(appDir, tokenFile), tok))

	client, err := GetClient(context.Background())
	require.NoError(t, err)
	assert.NotNil(t, client)
}

func TestGetClient_ConfigDirError(t *testing.T) {
	// Aponta XDG_CONFIG_HOME para um caminho impossível de criar (sub-dir de /nonexistent)
	// os.MkdirAll falha porque não há permissão para criar em /
	t.Setenv("XDG_CONFIG_HOME", "/nonexistent/deeply/nested")

	_, err := GetClient(context.Background())
	assert.Error(t, err)
}

func TestGetClient_NoCredentials(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	// Sem credentials.json — deve retornar erro
	_, err := GetClient(context.Background())
	assert.Error(t, err)
}

func TestGetClient_LoginFlow_Error(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	appDir := filepath.Join(tmp, appName)
	require.NoError(t, os.MkdirAll(appDir, 0o700))
	require.NoError(t, os.WriteFile(
		filepath.Join(appDir, credentialsFile),
		[]byte(fakeCredentials),
		0o600,
	))
	// Sem token.json → loadToken falha → loginFlow é acionado

	orig := openBrowserFn
	openBrowserFn = func(string) {}
	t.Cleanup(func() { openBrowserFn = orig })

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := GetClient(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "login")
}

func TestGetClient_EmptyRefreshToken_TriggersLoginFlow(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	appDir := filepath.Join(tmp, appName)
	require.NoError(t, os.MkdirAll(appDir, 0o700))
	require.NoError(t, os.WriteFile(
		filepath.Join(appDir, credentialsFile),
		[]byte(fakeCredentials),
		0o600,
	))

	// Token sem RefreshToken → branch token.RefreshToken == "" → loginFlow
	tok := &oauth2.Token{AccessToken: "access", RefreshToken: ""}
	require.NoError(t, saveToken(filepath.Join(appDir, tokenFile), tok))

	orig := openBrowserFn
	openBrowserFn = func(string) {}
	t.Cleanup(func() { openBrowserFn = orig })

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := GetClient(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "login")
}

func TestGetClient_SaveTokenError(t *testing.T) {
	// Servidor fake que retorna um token válido
	fakeToken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"access_token":"tok","token_type":"Bearer","refresh_token":"ref","expires_in":3600}`)
	}))
	defer fakeToken.Close()

	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	appDir := filepath.Join(tmp, appName)
	require.NoError(t, os.MkdirAll(appDir, 0o700))

	// Credentials com token_uri apontando para o servidor fake
	creds := `{"installed":{"client_id":"test.apps.googleusercontent.com","project_id":"test","auth_uri":"https://accounts.google.com/o/oauth2/auth","token_uri":"` + fakeToken.URL + `","client_secret":"test-secret","redirect_uris":["urn:ietf:wg:oauth:2.0:oob","http://localhost"]}}`
	require.NoError(t, os.WriteFile(filepath.Join(appDir, credentialsFile), []byte(creds), 0o600))

	// Sem token.json → loginFlow é acionado.
	// Diretório somente-leitura → saveToken falha após loginFlow ter sucesso.
	require.NoError(t, os.Chmod(appDir, 0o500))
	t.Cleanup(func() { _ = os.Chmod(appDir, 0o700) })

	urlCh := mockBrowser(t)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		_, err := GetClient(ctx)
		errCh <- err
	}()

	select {
	case authURL := <-urlCh:
		makeLoginFlowCallback(t, authURL)
	case <-time.After(5 * time.Second):
		t.Fatal("timeout esperando pela URL de autorização")
	}

	err := <-errCh
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "salvando token")
}

func TestSavingTokenSource_Token_SaveError(t *testing.T) {
	tok := &oauth2.Token{AccessToken: "new", RefreshToken: "ref"}
	ts := &savingTokenSource{
		base: &mockTokenSource{token: tok},
		path: "/nonexistent/dir/token.json", // caminho inválido → saveToken falha
		last: nil,                            // nil → tentará salvar
	}

	_, err := ts.Token()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "salvando token renovado")
}
