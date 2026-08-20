package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/tsuyoshi64/tsu-aggregator/internal/database"
)

func parsePublishedAt(pubDate string) sql.NullTime {
	if pubDate == "" {
		return sql.NullTime{Valid: false}
	}

	formats := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC822Z,
		time.RFC822,
		time.RFC3339,
	}

	for _, fmtStr := range formats {
		if t, err := time.Parse(fmtStr, pubDate); err == nil {
			return sql.NullTime{Time: t.UTC(), Valid: true}
		}
	}

	return sql.NullTime{Valid: false}
}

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
		description := sql.NullString{
			String: item.Description,
			Valid:  item.Description != "",
		}

		_, err = s.db.CreatePost(
			context.Background(),
			database.CreatePostParams{
				ID:          uuid.New(),
				CreatedAt:   time.Now().UTC(),
				UpdatedAt:   time.Now().UTC(),
				Title:       item.Title,
				Url:         item.Link,
				Description: description,
				PublishedAt: parsePublishedAt(item.PubDate),
				FeedID:      feedRecord.ID,
			},
		)
		if err != nil {
			if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
				continue
			}
			fmt.Printf("Unexpected error tracking post '%s': %v\n", item.Title, err)
		} else {
			fmt.Printf(" Saved: %s\n", item.Title)
		}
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
