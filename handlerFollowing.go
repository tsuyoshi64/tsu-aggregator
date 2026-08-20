package main

import (
	"context"
	"fmt"
)

func handlerFollowing(s *state, cmd command) error {
	user, err := s.db.GetUser(
		context.Background(),
		s.cfg.CurrentUsername,
	)
	if err != nil {
		return fmt.Errorf("must be logged in to viww followed feeds: %w", err)
	}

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
