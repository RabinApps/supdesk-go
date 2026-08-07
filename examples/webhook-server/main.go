package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/rabinapps/supdesk-go/supdesk"
)

func main() {
	secret := os.Getenv("SUPDESK_WEBHOOK_SECRET")
	if secret == "" {
		log.Fatal("SUPDESK_WEBHOOK_SECRET is required")
	}

	handler := func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		raw, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "read body", http.StatusBadRequest)
			return
		}

		event, err := supdesk.ConstructEvent(raw, r.Header.Get(supdesk.SignatureHeader), secret)
		if err != nil {
			http.Error(w, "bad signature", http.StatusUnauthorized)
			return
		}

		switch event.Event {
		case supdesk.EventWaitlistSignupJoined:
			var data map[string]any
			if err := json.Unmarshal(event.Data, &data); err == nil {
				fmt.Printf("waitlist signup joined: %v\n", data["email"])
			}
		case supdesk.EventPostStatusChanged:
			fmt.Printf("post status changed on project %s\n", event.ProjectID)
		default:
			fmt.Printf("received %s\n", event.Event)
		}

		w.WriteHeader(http.StatusNoContent)
	}

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, http.HandlerFunc(handler)))
}
