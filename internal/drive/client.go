package drive

import (
	"context"
	"sd-saves/internal/drive/auth"

	gdrive "google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

var newServiceFn = newService

func newService(ctx context.Context) (*gdrive.Service, error) {
	client, err := auth.GetClient(ctx)
	if err != nil {
		return nil, err
	}
	return gdrive.NewService(ctx, option.WithHTTPClient(client))
}
