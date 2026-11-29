package locale

import (
	"testing"

	"github.com/BurntSushi/toml"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

func newTestLocalizer(lang string) *i18n.Localizer {
	bundle := i18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("toml", toml.Unmarshal)
	entries, _ := localeFS.ReadDir("locales")
	for _, e := range entries {
		_, _ = bundle.LoadMessageFileFS(localeFS, "locales/"+e.Name())
	}
	return i18n.NewLocalizer(bundle, lang, language.English.String())
}

func withLang(t *testing.T, lang string) {
	t.Helper()
	orig := loc
	loc = newTestLocalizer(lang)
	t.Cleanup(func() { loc = orig })
}

// --- T ---

func TestT_English(t *testing.T) {
	withLang(t, "en")
	assert.Equal(t, "Logged in successfully!", T("logged_in"))
}

func TestT_PtBR(t *testing.T) {
	withLang(t, "pt-BR")
	assert.Equal(t, "Logado com sucesso!", T("logged_in"))
}

func TestT_UnknownID_ReturnsFallback(t *testing.T) {
	assert.Equal(t, "nonexistent_id", T("nonexistent_id"))
}

func TestT_TemplateData(t *testing.T) {
	withLang(t, "en")
	result := T("login_failed", map[string]any{"Err": "connection refused"})
	assert.Equal(t, "login failed: connection refused", result)
}

func TestT_TemplateData_PtBR(t *testing.T) {
	withLang(t, "pt-BR")
	result := T("login_failed", map[string]any{"Err": "connection refused"})
	assert.Equal(t, "login falhou: connection refused", result)
}

// --- detect ---

func TestDetect_ReadsLang(t *testing.T) {
	t.Setenv("LANGUAGE", "")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "pt_BR.UTF-8")
	assert.Equal(t, "pt-BR", detect())
}

func TestDetect_ReadsLanguage(t *testing.T) {
	t.Setenv("LANGUAGE", "fr_FR.UTF-8")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "")
	assert.Equal(t, "fr-FR", detect())
}

func TestDetect_FallsBackToEnglish(t *testing.T) {
	t.Setenv("LANGUAGE", "")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "")
	assert.Equal(t, "en", detect())
}

func TestDetect_PrioritizesLanguageOverLang(t *testing.T) {
	t.Setenv("LANGUAGE", "de_DE.UTF-8")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "en_US.UTF-8")
	assert.Equal(t, "de-DE", detect())
}

func TestDetect_LangWithoutEncoding(t *testing.T) {
	t.Setenv("LANGUAGE", "")
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "en_US")
	assert.Equal(t, "en-US", detect())
}
