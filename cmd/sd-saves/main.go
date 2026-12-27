package main

import (
	"io"
	"log"
	"log/slog"
	"os"
	"sd-saves/internal/locale"
	"sd-saves/internal/ui/screen"
	uitheme "sd-saves/internal/ui/theme"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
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

	a := app.New()
	a.Settings().SetTheme(uitheme.Theme{})
	w := a.NewWindow("sd-saves")
	w.SetContent(screen.NewSaveList(w))
	w.Resize(fyne.NewSize(1024, 560))
	w.ShowAndRun()
}
