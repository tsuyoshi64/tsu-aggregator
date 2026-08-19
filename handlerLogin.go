package main

import (
	"context"
	"errors"
	"fmt"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) == 0 {
		return errors.New("username required")
	}
	username := cmd.Args[0]

	_, err := s.db.GetUser(context.Background(), username)
	if err != nil {
		return fmt.Errorf("user '%s' does not exist in the database: %w", username, err)
	}

	if err := s.cfg.SetUser(username); err != nil {
		return fmt.Errorf("Error setting username: %w", err)
	}

	fmt.Printf("Username: %s has been successfully set.\n", username)
	return nil
}
