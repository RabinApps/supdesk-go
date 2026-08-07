package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/rabinapps/supdesk-go/supdesk"
)

func main() {
	apiKey := os.Getenv("SUPDESK_API_KEY")
	if apiKey == "" {
		log.Fatal("SUPDESK_API_KEY is required")
	}

	client, err := supdesk.New(apiKey)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	page, err := client.Submissions.List(ctx, supdesk.SubmissionsListParams{})
	if err != nil {
		log.Fatal(err)
	}
	for sub, err := range page.All(ctx) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("- %s (%s)\n", sub.Title, sub.Status)
	}

	// feedback, err := client.Feedback.Create(ctx, supdesk.FeedbackCreateParams{
	// 	Title: "Example feedback from supdesk-go",
	// 	Email: "you@example.com",
	// 	Body:  "Written by examples/quickstart.",
	// })
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Printf("created feedback %s\n", feedback.ID)
}
