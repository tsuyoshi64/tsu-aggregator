package main

import (
	"context"
	"fmt"

	"github.com/tsuyoshi64/tsu-aggregator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUsername)
		if err != nil {
			return fmt.Errorf("must be logged iin to perform this action: %w", err)
		}

		return handler(s, cmd, user)
	}
}
