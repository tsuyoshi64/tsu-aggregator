package main

import (
	"context"
	"fmt"
)

func hanlderAgg(s *state, cmd command) error {
	feedURL := "https://wagslane.dev/index.xml"

	fmt.Printf("Fetching feed from %s...\n", feedURL)

	feed, err := fetchFeed(context.Background(), feedURL)
	if err != nil {
		return fmt.Errorf("failed to aggerate feed data: %w", err)
	}

	fmt.Printf("Successfully detched feed: %s\n", feed.Channel.Title)
	fmt.Printf("Feed data Structure:\n%+v\n", feed)

	return nil
}
