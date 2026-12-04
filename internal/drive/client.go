package drive

import (
	"context"
	"log/slog"
	"sd-saves/internal/drive/auth"
	"sd-saves/internal/locale"

	gdrive "google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

var newServiceFn = newService

func newService(ctx context.Context) (*gdrive.Service, error) {
	client, err := auth.GetClient(ctx)
	if err != nil {
		return nil, err
	}
	svc, err := gdrive.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		slog.ErrorContext(ctx, locale.T("drive_service_init_error"), "err", err)
		return nil, err
	}
	return svc, nil
}
