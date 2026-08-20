package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/tsuyoshi64/tsu-aggregator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	var err error

	if len(cmd.Args) > 0 {
		limit, err = strconv.Atoi(cmd.Args[0])
		if err != nil {
			return fmt.Errorf("invalid limit parameter argument: %w", err)
		}
	}

	posts, err := s.db.GetPostsForUser(
		context.Background(),
		database.GetPostsForUserParams{
			UserID: user.ID,
			Limit:  int32(limit),
		},
	)
	if err != nil {
		return fmt.Errorf("failed to fetch browsable feed content: %w", err)
	}

	if len(posts) == 0 {
		fmt.Println("No posts found. Are you following any active feeds yet?")
		return nil
	}

	fmt.Printf("\n=== Browsing Latest %d Posts ===\n", len(posts))
	for _, post := range posts {
		pubTime := "Unknown"
		if post.PublishedAt.Valid {
			pubTime = post.PublishedAt.Time.Local().Format("2006-01-02 15:04")
		}

		fmt.Printf("\n[ %s ] %s\n", pubTime, post.Title)
		fmt.Printf("Link: %s\n", post.Url)
		if post.Description.Valid && post.Description.String != "" {
			fmt.Printf("Description: %s\n", post.Description.String)
		}
		fmt.Println("---------------------------------------------------------")
	}

	return nil
}
