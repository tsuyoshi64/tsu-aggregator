package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/tsuyoshi64/tsu-aggregator/internal/database"
)

func scrapeFeed(s *state) error {
	feedRecord, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("failed to look up next feed: %w", err)
	}

	now := time.Now().UTC()
	err = s.db.MarkFeedChecked(
		context.Background(),
		database.MarkFeedCheckedParams{
			ID: feedRecord.ID,
			LastFetchedAt: sql.NullTime{
				Time:  now,
				Valid: true,
			},
		})
	if err != nil {
		return fmt.Errorf("failed to update feed timestamp: %w", err)
	}

	fmt.Printf("\n--- Scraping Feed : %s (%s) ---\n", feedRecord.Name, feedRecord.Url)
	feedData, err := fetchFeed(context.Background(), feedRecord.Url)
	if err != nil {
		return fmt.Errorf("failed to fetch RSS data: %w", err)
	}

	if len(feedData.Channel.Item) == 0 {
		fmt.Println("No new posts discovered.")
		return nil
	}

	for _, item := range feedData.Channel.Item {
		fmt.Printf(" * %s\n", item.Title)
	}

	return nil
}

func hanlderAgg(s *state, cmd command) error {
	timeBetweenReq, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return fmt.Errorf("invalid duration format string: %w", err)
	}

	fmt.Printf("Colleting feeds every %s\n", timeBetweenReq)

	ticker := time.NewTicker(timeBetweenReq)
	defer ticker.Stop()

	for ; ; <-ticker.C {
		err := scrapeFeed(s)
		if err != nil {
			fmt.Printf("Scraping worker encountered an error: %v\n", err)
		}
	}
}
