package main

import (
	"context"
	"fmt"
)

func handlerListfeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("failed to fetch feeds list: %w", err)
	}

	for _, feed := range feeds {
		fmt.Printf("* Name:		  %s\n", feed.Feedname)
		fmt.Printf("  URL: 		  %s\n", feed.Url)
		fmt.Printf("  Created by:	%s\n", feed.Username)
		fmt.Println("-----------------------------------------------")
	}

	return nil
}
