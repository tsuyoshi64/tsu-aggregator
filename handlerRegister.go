package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/tsuyoshi64/tsu-aggregator/internal/database"
)

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Args) == 0 {
		return errors.New("username required")
	}

	username := cmd.Args[0]

	user, err := s.db.CreateUser(
		context.Background(),
		database.CreateUserParams{
			ID:        uuid.New(),
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			Name:      username,
		},
	)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			// Unique violation
			if pqErr.Code == "23505" {
				return fmt.Errorf("A user with the name '%s' already exists", username)
			}
		}
		return fmt.Errorf("failed to create user: %w", err)
	}

	if err := s.cfg.SetUser(username); err != nil {
		return fmt.Errorf("Error updating username: %w", err)
	}

	fmt.Printf("User %s was created.\n", username)
	fmt.Printf("User data: %+v\n", user)

	return nil
}
