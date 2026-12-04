package drive

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sd-saves/internal/locale"
	"strings"

	gdrive "google.golang.org/api/drive/v3"
)

func UploadFile(ctx context.Context, folderId string, path string) (*gdrive.File, error) {
	svc, err := newServiceFn(ctx)
	if err != nil {
		return nil, err
	}

	name := filepath.Base(path)
	slog.InfoContext(ctx, locale.T("drive_uploading_file"), "name", name, "folderId", folderId)

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	defer func() {
		if err := f.Close(); err != nil {
			slog.Error(locale.T("upload_file_close_failed"), "err", err)
		}
	}()

	res, err := listFiles(svc, folderId, name)
	if err != nil {
		return nil, err
	}

	var file *gdrive.File
	if len(res.Files) > 0 {
		file, err = updateFile(ctx, name, file, err, svc, res, f)
	} else {
		file, err = createFile(ctx, folderId, name, file, err, svc, f)
	}

	if err != nil {
		return nil, err
	}

	slog.InfoContext(ctx, locale.T("drive_file_uploaded"), "name", name, "id", file.Id)
	return file, nil
}

func listFiles(svc *gdrive.Service, folderId, name string) (*gdrive.FileList, error) {
	safeID := strings.ReplaceAll(folderId, "'", "\\'")
	safeName := strings.ReplaceAll(name, "'", "\\'")
	query := fmt.Sprintf("'%s' in parents and name='%s' and trashed=false", safeID, safeName)
	return svc.Files.List().Q(query).Fields("files(id)").Do()
}

func createFile(ctx context.Context, folderId string, name string, file *gdrive.File, err error, svc *gdrive.Service, f *os.File) (*gdrive.File, error) {
	slog.InfoContext(ctx, locale.T("drive_file_creating"), "name", name)
	file, err = svc.Files.Create(&gdrive.File{
		Name:    name,
		Parents: []string{folderId},
	}).Media(f).Fields("id, name, modifiedTime").Do()
	return file, err
}

func updateFile(ctx context.Context, name string, file *gdrive.File, err error, svc *gdrive.Service, res *gdrive.FileList, f *os.File) (*gdrive.File, error) {
	slog.InfoContext(ctx, locale.T("drive_file_updating"), "name", name)
	file, err = svc.Files.Update(res.Files[0].Id, &gdrive.File{}).Media(f).Fields("id, name, modifiedTime").Do()
	return file, err
}
