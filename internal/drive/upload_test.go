package drive

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gdrive "google.golang.org/api/drive/v3"
)

func tempFile(t *testing.T, name, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func TestUploadFile_CreatesNewFile(t *testing.T) {
	path := tempFile(t, "save.zip", "data")
	svc := newFakeSvc(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			json.NewEncoder(w).Encode(map[string]any{"files": []any{}})
		case http.MethodPost:
			json.NewEncoder(w).Encode(map[string]any{"id": "new-file-id", "name": "save.zip"})
		}
	}))
	overrideNewService(t, svc)

	file, err := UploadFile(context.Background(), "folder-id", path)
	require.NoError(t, err)
	assert.Equal(t, "new-file-id", file.Id)
}

func TestUploadFile_UpdatesExistingFile(t *testing.T) {
	path := tempFile(t, "save.zip", "data")
	svc := newFakeSvc(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			json.NewEncoder(w).Encode(map[string]any{
				"files": []map[string]any{{"id": "existing-id"}},
			})
		case http.MethodPatch:
			json.NewEncoder(w).Encode(map[string]any{"id": "existing-id", "name": "save.zip"})
		}
	}))
	overrideNewService(t, svc)

	file, err := UploadFile(context.Background(), "folder-id", path)
	require.NoError(t, err)
	assert.Equal(t, "existing-id", file.Id)
}

func TestUploadFile_ListError(t *testing.T) {
	path := tempFile(t, "save.zip", "data")
	svc := newFakeSvc(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "forbidden", http.StatusForbidden)
	}))
	overrideNewService(t, svc)

	_, err := UploadFile(context.Background(), "folder-id", path)
	assert.Error(t, err)
}

func TestUploadFile_CreateError(t *testing.T) {
	path := tempFile(t, "save.zip", "data")
	svc := newFakeSvc(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			json.NewEncoder(w).Encode(map[string]any{"files": []any{}})
		case http.MethodPost:
			http.Error(w, "quota exceeded", http.StatusTooManyRequests)
		}
	}))
	overrideNewService(t, svc)

	_, err := UploadFile(context.Background(), "folder-id", path)
	assert.Error(t, err)
}

func TestUploadFile_UpdateError(t *testing.T) {
	path := tempFile(t, "save.zip", "data")
	svc := newFakeSvc(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			json.NewEncoder(w).Encode(map[string]any{
				"files": []map[string]any{{"id": "existing-id"}},
			})
		case http.MethodPatch:
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
	}))
	overrideNewService(t, svc)

	_, err := UploadFile(context.Background(), "folder-id", path)
	assert.Error(t, err)
}

func TestUploadFile_NewServiceError(t *testing.T) {
	path := tempFile(t, "save.zip", "data")
	orig := newServiceFn
	newServiceFn = func(_ context.Context) (*gdrive.Service, error) {
		return nil, errors.New("auth failed")
	}
	t.Cleanup(func() { newServiceFn = orig })

	_, err := UploadFile(context.Background(), "folder-id", path)
	assert.ErrorContains(t, err, "auth failed")
}

func TestUploadFile_FileNotFound(t *testing.T) {
	svc := newFakeSvc(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	overrideNewService(t, svc)

	_, err := UploadFile(context.Background(), "folder-id", "/nonexistent/path/save.zip")
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestUploadFile_EscapesSingleQuotesInQuery(t *testing.T) {
	path := tempFile(t, "save's.zip", "data")
	var capturedQuery string
	svc := newFakeSvc(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			capturedQuery = r.URL.Query().Get("q")
			json.NewEncoder(w).Encode(map[string]any{"files": []any{}})
		} else {
			json.NewEncoder(w).Encode(map[string]any{"id": "new-id", "name": "save's.zip"})
		}
	}))
	overrideNewService(t, svc)

	_, err := UploadFile(context.Background(), "fold'er-id", path)
	require.NoError(t, err)
	assert.True(t, strings.Contains(capturedQuery, `fold\'er-id`), "folderId should be escaped")
	assert.True(t, strings.Contains(capturedQuery, `save\'s.zip`), "filename should be escaped")
}
