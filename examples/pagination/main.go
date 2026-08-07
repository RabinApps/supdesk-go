package main

import (
	"context"
	"errors"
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
	page, err := client.Changelog.List(ctx, supdesk.ChangelogListParams{})
	if err != nil {
		log.Fatal(err)
	}

	for {
		for _, entry := range page.Data {
			fmt.Printf("%s %s\n", entry.ID, entry.Title)
		}
		if !page.HasNextPage() {
			break
		}
		page, err = page.Next(ctx)
		if err != nil {
			log.Fatal(err)
		}
	}

	first, err := client.Articles.List(ctx, supdesk.ArticleListParams{})
	if err != nil {
		log.Fatal(err)
	}
	all, err := first.ToSlice(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("collected %d articles in memory\n", len(all))

	_, err = page.Next(ctx)
	if !errors.Is(err, supdesk.ErrNoNextPage) {
		log.Fatalf("expected ErrNoNextPage, got %v", err)
	}
	fmt.Println("confirmed we reached the last page")
}
