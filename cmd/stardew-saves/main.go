package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	drive "stardew-saves/internal/drive/auth"
)

func main() {

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	client, err := drive.GetClient(ctx)
	if err != nil {
		log.Fatalf("login falhou: %v", err)
	}

	fmt.Println("Logado com sucesso!")

	resp, err := client.Get("https://www.googleapis.com/drive/v3/about?fields=user(displayName,emailAddress)")
	if err != nil {
		log.Fatalf("requisição falhou: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Fatalf("Google recusou (%s): %s", resp.Status, body)
	}

	var about struct {
		User struct {
			DisplayName  string `json:"displayName"`
			EmailAddress string `json:"emailAddress"`
		} `json:"user"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&about); err != nil {
		log.Fatalf("lendo resposta: %v", err)
	}

	//fmt.Printf("Logado como %s <%s>\n", about.User.DisplayName, about.User.EmailAddress)
	//
	//a := app.New()
	//a.Settings().SetTheme(theme.DefaultTheme())
	//
	//w := a.NewWindow("Hello")
	//
	//w.SetContent(widget.NewLabel("Hello World"))
	//w.ShowAndRun()
}
