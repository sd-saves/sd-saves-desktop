package main

import (
	"context"
	"io"
	"log"
	"log/slog"
	"os"
	"os/signal"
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

	_ = ctx // TODO: implement commands
}
