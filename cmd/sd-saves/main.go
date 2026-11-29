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
)

func main() {

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	client, err := auth.GetClient(ctx)
	if err != nil {
		log.Fatalf("login failed: %v", err)
	}

	fmt.Println("Logged in successfully!")

	resp, err := client.Get("https://www.googleapis.com/drive/v3/about?fields=user(displayName,emailAddress)")
	if err != nil {
		log.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Fatalf("Google rejected (%s): %s", resp.Status, body)
	}

	var about struct {
		User struct {
			DisplayName  string `json:"displayName"`
			EmailAddress string `json:"emailAddress"`
		} `json:"user"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&about); err != nil {
		log.Fatalf("reading response: %v", err)
	}

}
