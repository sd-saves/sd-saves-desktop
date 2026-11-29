package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- LoadOrCreate ---

func TestLoadOrCreate_CreatesFileWhenNotExists(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "subdir", "config.ini")

	cfg, err := LoadOrCreate(path)
	require.NoError(t, err)

	assert.Equal(t, "st-saves", cfg.Drive.Folder)

	_, err = os.Stat(path)
	require.NoError(t, err)
}

func TestLoadOrCreate_LoadsExistingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.ini")

	content := "[drive]\nfolder = my-folder\n\n[saves]\ndir = /my/saves\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	cfg, err := LoadOrCreate(path)
	require.NoError(t, err)

	assert.Equal(t, "my-folder", cfg.Drive.Folder)
	assert.Equal(t, "/my/saves", cfg.Saves.Dir)
}

func TestLoadOrCreate_InvalidINI(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.ini")

	require.NoError(t, os.WriteFile(path, []byte("{{not valid ini"), 0o600))

	_, err := LoadOrCreate(path)
	assert.Error(t, err)
}

func TestLoadOrCreate_StatError(t *testing.T) {
	// Usa um arquivo regular como componente do path para forçar erro de stat
	dir := t.TempDir()
	block := filepath.Join(dir, "blocking-file")
	require.NoError(t, os.WriteFile(block, []byte("x"), 0o600))

	path := filepath.Join(block, "config.ini")

	_, err := LoadOrCreate(path)
	assert.Error(t, err)
}

func TestLoadOrCreate_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.ini")

	cfg1, err := LoadOrCreate(path)
	require.NoError(t, err)

	cfg2, err := LoadOrCreate(path)
	require.NoError(t, err)

	assert.Equal(t, cfg1.Drive.Folder, cfg2.Drive.Folder)
	assert.Equal(t, cfg1.Saves.Dir, cfg2.Saves.Dir)
}

// --- FindSavedFile ---

func TestFindSavedFile_ReturnsFirstCandidateWhenNoneExist(t *testing.T) {
	orig := candidates
	candidates = []string{"/nonexistent/path/one", "/nonexistent/path/two"}
	t.Cleanup(func() { candidates = orig })

	result := FindSavedFile()
	assert.Equal(t, "/nonexistent/path/one", result)
}

func TestFindSavedFile_ReturnsFirstExistingDir(t *testing.T) {
	dir1 := t.TempDir()
	dir2 := t.TempDir()

	orig := candidates
	candidates = []string{"/nonexistent/path", dir1, dir2}
	t.Cleanup(func() { candidates = orig })

	result := FindSavedFile()
	assert.Equal(t, dir1, result)
}

func TestFindSavedFile_SkipsFileNotDir(t *testing.T) {
	dir := t.TempDir()
	fileNotDir := filepath.Join(dir, "not-a-dir.txt")
	require.NoError(t, os.WriteFile(fileNotDir, []byte("x"), 0o600))

	realDir := t.TempDir()

	orig := candidates
	candidates = []string{fileNotDir, realDir}
	t.Cleanup(func() { candidates = orig })

	result := FindSavedFile()
	assert.Equal(t, realDir, result)
}
