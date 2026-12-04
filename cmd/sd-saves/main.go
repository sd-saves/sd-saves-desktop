package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"sd-saves/internal/drive"
	"sd-saves/internal/locale"
)

func main() {

	logFile, err := os.OpenFile("sd-saves.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)

	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := logFile.Close(); err != nil {
			slog.Error(locale.T("log_file_close_failed"), "err", err)
		}
	}()

	slog.SetDefault(slog.New(slog.NewTextHandler(
		io.MultiWriter(os.Stdout, logFile),
		&slog.HandlerOptions{Level: slog.LevelInfo},
	)))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	folderID, err := drive.FindOrCreateFolder(ctx, "sd-saves")

	if err != nil {
		log.Fatal(err)
	}

	files, err := drive.ListFiles(ctx, folderID)

	for _, f := range files {
		fmt.Printf("name=%s id=%s\n", f.Name, f.Id)
	}

	uploaded, err := drive.UploadFile(ctx, folderID, "testFile.xml")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("uploaded: name=%s id=%s\n", uploaded.Name, uploaded.Id)

	files, err = drive.ListFiles(ctx, folderID)

	for _, f := range files {
		fmt.Printf("name=%s id=%s\n", f.Name, f.Id)
	}

	err = drive.DownloadFile(ctx, folderID, "testFile.xml", "testFile_downloaded.xml")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("downloaded: testFile_downloaded.xml")

}
