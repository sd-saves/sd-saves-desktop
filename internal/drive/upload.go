package drive

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"sd-saves/internal/locale"

	gdrive "google.golang.org/api/drive/v3"
)

func UploadFile(ctx context.Context, folderId string, path string) (*gdrive.File, error) {
	svc, err := newServiceFn(ctx)
	if err != nil {
		slog.ErrorContext(ctx, locale.T("drive_new_service_error"), "err", err)
		return nil, err
	}

	name := filepath.Base(path)
	slog.InfoContext(ctx, locale.T("drive_uploading_file"), "name", name, "folderId", folderId)

	f, err := os.Open(path)
	if err != nil {
		slog.ErrorContext(ctx, locale.T("drive_open_file_error"), "path", path, "err", err)
		return nil, err
	}

	defer func() {
		if err := f.Close(); err != nil {
			slog.Error(locale.T("upload_file_close_failed"), "err", err)
		}
	}()

	res, err := listFiles(svc, folderId, name)
	if err != nil {
		slog.ErrorContext(ctx, locale.T("drive_check_existing_error"), "name", name, "err", err)
		return nil, err
	}

	var file *gdrive.File
	if len(res.Files) > 0 {
		file, err = updateFile(ctx, name, svc, res, f)
	} else {
		file, err = createFile(ctx, folderId, name, svc, f)
	}

	if err != nil {
		slog.ErrorContext(ctx, locale.T("drive_upload_api_error"), "name", name, "err", err)
		return nil, err
	}

	slog.InfoContext(ctx, locale.T("drive_file_uploaded"), "name", name, "id", file.Id)
	return file, nil
}

func createFile(ctx context.Context, folderId string, name string, svc *gdrive.Service, f *os.File) (*gdrive.File, error) {
	slog.InfoContext(ctx, locale.T("drive_file_creating"), "name", name)
	return svc.Files.Create(&gdrive.File{
		Name:    name,
		Parents: []string{folderId},
	}).Media(f).Fields("id, name, modifiedTime").Do()
}

func updateFile(ctx context.Context, name string, svc *gdrive.Service, res *gdrive.FileList, f *os.File) (*gdrive.File, error) {
	slog.InfoContext(ctx, locale.T("drive_file_updating"), "name", name)
	return svc.Files.Update(res.Files[0].Id, &gdrive.File{}).Media(f).Fields("id, name, modifiedTime").Do()
}
