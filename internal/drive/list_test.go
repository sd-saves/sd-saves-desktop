package drive

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gdrive "google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

// newFakeSvc creates a gdrive.Service backed by a fake HTTP server.
func newFakeSvc(t *testing.T, handler http.Handler) *gdrive.Service {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	svc, err := gdrive.NewService(context.Background(),
		option.WithoutAuthentication(),
		option.WithEndpoint(srv.URL+"/"),
	)
	require.NoError(t, err)
	return svc
}

// overrideNewService replaces newServiceFn for the duration of the test.
func overrideNewService(t *testing.T, svc *gdrive.Service) {
	t.Helper()
	orig := newServiceFn
	newServiceFn = func(_ context.Context) (*gdrive.Service, error) { return svc, nil }
	t.Cleanup(func() { newServiceFn = orig })
}

// --- ListFiles ---

func TestListFiles_ReturnsFiles(t *testing.T) {
	svc := newFakeSvc(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"files": []map[string]any{
				{"id": "id1", "name": "save1.zip"},
				{"id": "id2", "name": "save2.zip"},
			},
		})
	}))
	overrideNewService(t, svc)

	files, err := ListFiles(context.Background(), "folder-id")
	require.NoError(t, err)
	assert.Len(t, files, 2)
	assert.Equal(t, "id1", files[0].Id)
	assert.Equal(t, "id2", files[1].Id)
}

func TestListFiles_EmptyFolder(t *testing.T) {
	svc := newFakeSvc(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"files": []any{}})
	}))
	overrideNewService(t, svc)

	files, err := ListFiles(context.Background(), "folder-id")
	require.NoError(t, err)
	assert.Empty(t, files)
}

func TestListFiles_APIError(t *testing.T) {
	svc := newFakeSvc(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}))
	overrideNewService(t, svc)

	_, err := ListFiles(context.Background(), "folder-id")
	assert.Error(t, err)
}

func TestListFiles_NewServiceError(t *testing.T) {
	orig := newServiceFn
	newServiceFn = func(_ context.Context) (*gdrive.Service, error) {
		return nil, errors.New("auth failed")
	}
	t.Cleanup(func() { newServiceFn = orig })

	_, err := ListFiles(context.Background(), "folder-id")
	assert.ErrorContains(t, err, "auth failed")
}

// --- FindOrCreateFolder ---

func TestFindOrCreateFolder_FolderExists(t *testing.T) {
	svc := newFakeSvc(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"files": []map[string]any{{"id": "existing-id"}},
		})
	}))
	overrideNewService(t, svc)

	id, err := FindOrCreateFolder(context.Background(), "sd-saves")
	require.NoError(t, err)
	assert.Equal(t, "existing-id", id)
}

func TestFindOrCreateFolder_NotFound_Creates(t *testing.T) {
	svc := newFakeSvc(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			json.NewEncoder(w).Encode(map[string]any{"files": []any{}})
		case http.MethodPost:
			json.NewEncoder(w).Encode(map[string]any{"id": "new-folder-id"})
		}
	}))
	overrideNewService(t, svc)

	id, err := FindOrCreateFolder(context.Background(), "sd-saves")
	require.NoError(t, err)
	assert.Equal(t, "new-folder-id", id)
}

func TestFindOrCreateFolder_FindError(t *testing.T) {
	svc := newFakeSvc(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "forbidden", http.StatusForbidden)
	}))
	overrideNewService(t, svc)

	_, err := FindOrCreateFolder(context.Background(), "sd-saves")
	assert.Error(t, err)
}

func TestFindOrCreateFolder_CreateError(t *testing.T) {
	svc := newFakeSvc(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			json.NewEncoder(w).Encode(map[string]any{"files": []any{}})
		case http.MethodPost:
			http.Error(w, "quota exceeded", http.StatusTooManyRequests)
		}
	}))
	overrideNewService(t, svc)

	_, err := FindOrCreateFolder(context.Background(), "sd-saves")
	assert.Error(t, err)
}

func TestFindOrCreateFolder_NewServiceError(t *testing.T) {
	orig := newServiceFn
	newServiceFn = func(_ context.Context) (*gdrive.Service, error) {
		return nil, errors.New("auth failed")
	}
	t.Cleanup(func() { newServiceFn = orig })

	_, err := FindOrCreateFolder(context.Background(), "sd-saves")
	assert.ErrorContains(t, err, "auth failed")
}
