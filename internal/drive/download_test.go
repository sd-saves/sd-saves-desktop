package drive

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gdrive "google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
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

func TestDownloadFile_MkdirError(t *testing.T) {
	// block the directory by placing a file at the parent path
	blocker := filepath.Join(t.TempDir(), "blocker")
	require.NoError(t, os.WriteFile(blocker, []byte("x"), 0o600))
	dest := filepath.Join(blocker, "save.zip")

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
	assert.Error(t, err)
}

func TestDownloadFile_CreateFileError(t *testing.T) {
	// make destPath a directory so os.Create fails
	dest := filepath.Join(t.TempDir(), "save.zip")
	require.NoError(t, os.Mkdir(dest, 0o700))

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
	assert.Error(t, err)
}

func TestDownloadFile_CopyError(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "save.zip")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("alt") == "media" {
			hj := w.(http.Hijacker)
			conn, bufrw, _ := hj.Hijack()
			// advertise Content-Length: 1000 but close after a few bytes
			bufrw.WriteString("HTTP/1.1 200 OK\r\nContent-Length: 1000\r\n\r\nshort")
			bufrw.Flush()
			conn.Close()
			return
		}
		json.NewEncoder(w).Encode(map[string]any{
			"files": []map[string]any{{"id": "file-id"}},
		})
	}))
	t.Cleanup(srv.Close)

	svc, err := gdrive.NewService(context.Background(),
		option.WithoutAuthentication(),
		option.WithEndpoint(srv.URL+"/"),
	)
	require.NoError(t, err)
	overrideNewService(t, svc)

	err = DownloadFile(context.Background(), "folder-id", "save.zip", dest)
	assert.Error(t, err)
}
