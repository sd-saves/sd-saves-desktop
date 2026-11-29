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
	"sd-saves/internal/drive/auth"
	"sd-saves/internal/locale"
)

func main() {

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	client, err := auth.GetClient(ctx)
	if err != nil {
		log.Fatal(locale.T("login_failed", map[string]any{"Err": err}))
	}

	fmt.Println(locale.T("logged_in"))

	resp, err := client.Get("https://www.googleapis.com/drive/v3/about?fields=user(displayName,emailAddress)")
	if err != nil {
		log.Fatal(locale.T("request_failed", map[string]any{"Err": err}))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Fatal(locale.T("google_rejected", map[string]any{"Status": resp.Status, "Body": string(body)}))
	}

	var about struct {
		User struct {
			DisplayName  string `json:"displayName"`
			EmailAddress string `json:"emailAddress"`
		} `json:"user"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&about); err != nil {
		log.Fatal(locale.T("reading_response", map[string]any{"Err": err}))
	}

}
