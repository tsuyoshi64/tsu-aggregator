package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/tsuyoshi64/tsu-aggregator/internal/database"
)

func handlerAddfeed(s *state, cmd command, user database.User) error {
	feedName := cmd.Args[0]
	feedURL := cmd.Args[1]

	feed, err := s.db.CreateFeed(
		context.Background(),
		database.CreateFeedParams{
			ID:        uuid.New(),
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			Name:      feedName,
			Url:       feedURL,
			UserID:    user.ID,
		},
	)
	if err != nil {
		return fmt.Errorf("could not create feed entry: %w", err)
	}
	_, err = s.db.CreateFeedFollow(
		context.Background(),
		database.CreateFeedFollowParams{
			ID:        uuid.New(),
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			UserID:    user.ID,
			FeedID:    feed.ID,
		},
	)
	if err != nil {
		return fmt.Errorf("feed created but auto-follow failed: %w", err)
	}

	fmt.Println("Feed successfully added!")
	fmt.Printf("Logged feed deatails: %+v\n", feed)

	return nil
}
