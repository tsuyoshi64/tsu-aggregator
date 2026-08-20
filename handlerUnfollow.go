package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/tsuyoshi64/tsu-aggregator/internal/database"
)

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) == 0 {
		return errors.New("expected a feed URL string")
	}

	feedURL := cmd.Args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), feedURL)
	if err != nil {
		return fmt.Errorf("feed with URL '%s' could not be foundL %w", feedURL, err)
	}

	err = s.db.DeleteFeedFollow(
		context.Background(),
		database.DeleteFeedFollowParams{
			UserID: user.ID,
			FeedID: feed.ID,
		},
	)
	if err != nil {
		return fmt.Errorf("failed to unfollow selected feed: %w", err)
	}

	fmt.Printf("You have successfully unfollowed the feed: '%s'\n", feed.Name)
	return nil
}
