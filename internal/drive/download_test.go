package drive

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gdrive "google.golang.org/api/drive/v3"
)

func TestDownloadFile_Success(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "save.zip")
	svc := newFakeSvc(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("alt") == "media" {
			w.Write([]byte("file-content"))
			return
		}
		json.NewEncoder(w).Encode(map[string]any{
			"files": []map[string]any{{"id": "file-id"}},
		})
	}))
	overrideNewService(t, svc)

	err := DownloadFile(context.Background(), "folder-id", "save.zip", dest)
	require.NoError(t, err)
	content, err := os.ReadFile(dest)
	require.NoError(t, err)
	assert.Equal(t, "file-content", string(content))
}

func TestDownloadFile_FileNotFound(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "save.zip")
	svc := newFakeSvc(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"files": []any{}})
	}))
	overrideNewService(t, svc)

	err := DownloadFile(context.Background(), "folder-id", "save.zip", dest)
	assert.Error(t, err)
}

func TestDownloadFile_ListError(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "save.zip")
	svc := newFakeSvc(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "forbidden", http.StatusForbidden)
	}))
	overrideNewService(t, svc)

	err := DownloadFile(context.Background(), "folder-id", "save.zip", dest)
	assert.Error(t, err)
}

func TestDownloadFile_DownloadError(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "save.zip")
	svc := newFakeSvc(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("alt") == "media" {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{
			"files": []map[string]any{{"id": "file-id"}},
		})
	}))
	overrideNewService(t, svc)

	err := DownloadFile(context.Background(), "folder-id", "save.zip", dest)
	assert.Error(t, err)
}

func TestDownloadFile_NewServiceError(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "save.zip")
	orig := newServiceFn
	newServiceFn = func(_ context.Context) (*gdrive.Service, error) {
		return nil, errors.New("auth failed")
	}
	t.Cleanup(func() { newServiceFn = orig })

	err := DownloadFile(context.Background(), "folder-id", "save.zip", dest)
	assert.ErrorContains(t, err, "auth failed")
}

func TestDownloadFile_CreatesDestDirectory(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "subdir", "nested", "save.zip")
	svc := newFakeSvc(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("alt") == "media" {
			w.Write([]byte("content"))
			return
		}
		json.NewEncoder(w).Encode(map[string]any{
			"files": []map[string]any{{"id": "file-id"}},
		})
	}))
	overrideNewService(t, svc)

	err := DownloadFile(context.Background(), "folder-id", "save.zip", dest)
	require.NoError(t, err)
	assert.FileExists(t, dest)
}
