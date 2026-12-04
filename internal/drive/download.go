package drive

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sd-saves/internal/locale"

	gdrive "google.golang.org/api/drive/v3"
)

func DownloadFile(ctx context.Context, folderId, name, destPath string) error {
	svc, err := newServiceFn(ctx)
	if err != nil {
		slog.ErrorContext(ctx, locale.T("drive_new_service_error"), "err", err)
		return err
	}

	slog.InfoContext(ctx, locale.T("drive_downloading_file"), "name", name, "folderId", folderId)

	res, err := listFiles(svc, folderId, name)
	if err != nil {
		slog.ErrorContext(ctx, locale.T("drive_download_list_error"), "name", name, "err", err)
		return err
	}
	if len(res.Files) == 0 {
		return fmt.Errorf("%s", locale.T("drive_file_not_found", map[string]any{"Name": name}))
	}

	if err := fetchAndSave(ctx, svc, res.Files[0].Id, destPath, name); err != nil {
		slog.ErrorContext(ctx, locale.T("drive_fetch_save_error"), "name", name, "dest", destPath, "err", err)
		return err
	}

	slog.InfoContext(ctx, locale.T("drive_file_downloaded"), "name", name, "dest", destPath)
	return nil
}

func fetchAndSave(ctx context.Context, svc *gdrive.Service, fileId, destPath, name string) error {
	resp, err := svc.Files.Get(fileId).Context(ctx).Download()

	if err != nil {
		slog.ErrorContext(ctx, locale.T("drive_file_download_error", map[string]any{"Name": name}), "err", err)
		return fmt.Errorf("%s", locale.T("drive_file_download_error", map[string]any{"Name": name}))
	}

	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.ErrorContext(ctx, locale.T("drive_file_download_close_error"), "name", name, "error", err)
		}
	}()

	if err := os.MkdirAll(filepath.Dir(destPath), 0o700); err != nil {
		slog.ErrorContext(ctx, locale.T("drive_file_download_mkdir_error", map[string]any{"Path": destPath}), "err", err)
		return fmt.Errorf("%s", locale.T("drive_file_download_mkdir_error", map[string]any{"Path": destPath}))
	}

	f, err := os.Create(destPath)

	if err != nil {
		slog.ErrorContext(ctx, locale.T("drive_file_download_create_error", map[string]any{"Path": destPath}), "err", err)
		return fmt.Errorf("%s", locale.T("drive_file_download_create_error", map[string]any{"Path": destPath}))
	}

	defer func() {
		if err := f.Close(); err != nil {
			slog.Error(locale.T("download_file_close_failed"), "err", err)
		}
	}()

	_, err = io.Copy(f, resp.Body)

	if err != nil {
		slog.Error(locale.T("drive_file_download_copy_error"), "name", name, "error", err)
	}

	return err
}
