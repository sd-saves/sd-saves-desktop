package auth

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	gdrive "google.golang.org/api/drive/v3"

	"sd-saves/internal/locale"
)

const tokenFile = "token.json"
const credentialsFile = "credentials.json"
const appName = "stardew-saves"

func GetClient(ctx context.Context) (*http.Client, error) {
	dir, err := configDir()
	if err != nil {
		return nil, err
	}

	tokenPath := filepath.Join(dir, tokenFile)

	config, err := getConfig(filepath.Join(dir, credentialsFile))
	if err != nil {
		return nil, fmt.Errorf("reading credentials: %v", err)
	}

	token, err := loadToken(tokenPath)
	if err != nil || token.RefreshToken == "" {
		token, err = loginFlow(ctx, config)
		if err != nil {
			return nil, fmt.Errorf("login: %w", err)
		}
		if err := saveToken(tokenPath, token); err != nil {
			return nil, fmt.Errorf("saving token: %w", err)
		}
	}

	ts := &savingTokenSource{
		base:      config.TokenSource(ctx, token),
		path:      tokenPath,
		last:      token,
		config:    config,
		ctx:       ctx,
		reloginFn: loginFlow,
	}

	return oauth2.NewClient(ctx, ts), nil
}

func configDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, appName)
	return dir, os.MkdirAll(dir, 0o700)
}

func getConfig(path string) (*oauth2.Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return google.ConfigFromJSON(b, gdrive.DriveScope)
}

func loadToken(path string) (*oauth2.Token, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var tok oauth2.Token

	if err := json.Unmarshal(b, &tok); err != nil {
		return nil, err
	}

	return &tok, nil
}

func saveToken(path string, tok *oauth2.Token) error {
	b, err := json.Marshal(tok)
	if err != nil {
		return err
	}

	tmp := path + ".tmp"

	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		_ = os.Remove(tmp)
		return err
	}

	return os.Rename(tmp, path)
}

type savingTokenSource struct {
	mu        sync.Mutex
	base      oauth2.TokenSource
	path      string
	last      *oauth2.Token
	config    *oauth2.Config
	ctx       context.Context
	reloginFn func(context.Context, *oauth2.Config) (*oauth2.Token, error)
}

func (s *savingTokenSource) Token() (*oauth2.Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tok, err := s.base.Token()
	if err != nil {
		if s.reloginFn == nil || !isInvalidGrant(err) {
			return nil, err
		}
		tok, err = s.reloginFn(s.ctx, s.config)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", locale.T("relogin_failed"), err)
		}
		s.base = s.config.TokenSource(s.ctx, tok)
		s.last = nil
	}

	if s.last == nil || tok.AccessToken != s.last.AccessToken {
		if err := saveToken(s.path, tok); err != nil {
			return nil, fmt.Errorf("saving renewed token: %w", err)
		}
		s.last = tok
	}
	return tok, nil
}

func isInvalidGrant(err error) bool {
	var re *oauth2.RetrieveError
	if errors.As(err, &re) {
		return re.ErrorCode == "invalid_grant"
	}
	return false
}
