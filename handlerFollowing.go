package main

import (
	"context"
	"fmt"

	"github.com/tsuyoshi64/tsu-aggregator/internal/database"
)

func handlerFollowing(s *state, cmd command, user database.User) error {
	follows, err := s.db.GetFeedFollowsForUser(
		context.Background(),
		user.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to process tracking follows: %w", err)
	}
	if len(follows) == 0 {
		fmt.Println("You are not following nay feeds yet.")
		return nil
	}

	fmt.Printf("Feeds followed by '%s':\n", user.Name)
	for _, follow := range follows {
		fmt.Printf("* %s\n", follow.FeedName)
	}

	return nil
}
