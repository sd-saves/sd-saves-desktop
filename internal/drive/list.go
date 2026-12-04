package drive

import (
	"context"
	"fmt"
	"log/slog"
	"sd-saves/internal/locale"
	"strings"

	gdrive "google.golang.org/api/drive/v3"
)

const folderMimeType = "application/vnd.google-apps.folder"

func ListFiles(ctx context.Context, folderId string) ([]*gdrive.File, error) {
	svc, err := newServiceFn(ctx)
	if err != nil {
		slog.ErrorContext(ctx, locale.T("drive_new_service_error"), "err", err)
		return nil, err
	}

	slog.InfoContext(ctx, locale.T("drive_listing_files"), "folderId", folderId)
	safeID := strings.ReplaceAll(folderId, "'", "\\'")
	query := fmt.Sprintf("'%s' in parents and trashed = false", safeID)
	res, err := svc.Files.List().Q(query).Fields("files(id, name, modifiedTime)").Do()
	if err != nil {
		slog.ErrorContext(ctx, locale.T("drive_list_files_api_error"), "err", err)
		return nil, err
	}
	slog.InfoContext(ctx, locale.T("drive_files_listed"), "count", len(res.Files))
	return res.Files, nil
}

func listFiles(svc *gdrive.Service, folderId, name string) (*gdrive.FileList, error) {
	safeID := strings.ReplaceAll(folderId, "'", "\\'")
	safeName := strings.ReplaceAll(name, "'", "\\'")
	query := fmt.Sprintf("'%s' in parents and name='%s' and trashed=false", safeID, safeName)
	return svc.Files.List().Q(query).Fields("files(id)").Do()
}

func FindOrCreateFolder(ctx context.Context, name string) (string, error) {
	svc, err := newServiceFn(ctx)
	if err != nil {
		slog.ErrorContext(ctx, locale.T("drive_new_service_error"), "err", err)
		return "", err
	}

	res, err := findFolder(svc, name)
	if err != nil {
		slog.ErrorContext(ctx, locale.T("drive_find_folder_error"), "name", name, "err", err)
		return "", err
	}

	if len(res.Files) > 0 {
		slog.InfoContext(ctx, locale.T("drive_folder_found"), "name", name, "id", res.Files[0].Id)
		return res.Files[0].Id, nil
	}

	slog.InfoContext(ctx, locale.T("drive_folder_not_found_creating"), "name", name)
	folder, err := createFolder(svc, name)
	if err != nil {
		slog.ErrorContext(ctx, locale.T("drive_create_folder_error"), "name", name, "err", err)
		return "", err
	}
	slog.InfoContext(ctx, locale.T("drive_folder_created"), "name", name, "id", folder.Id)
	return folder.Id, nil
}

func createFolder(svc *gdrive.Service, name string) (*gdrive.File, error) {
	return svc.Files.Create(&gdrive.File{
		Name:     name,
		MimeType: folderMimeType,
	}).Fields("id").Do()
}

func findFolder(svc *gdrive.Service, name string) (*gdrive.FileList, error) {
	safeName := strings.ReplaceAll(name, "'", "\\'")
	query := fmt.Sprintf("mimeType='%s' and name='%s' and trashed=false", folderMimeType, safeName)
	return svc.Files.List().Q(query).Fields("files(id)").Do()
}
