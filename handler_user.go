package main

import (
	"errors"
	"fmt"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) == 0 {
		return errors.New("username required")
	}

	if err := s.cfg.SetUser(cmd.Args[0]); err != nil {
		return fmt.Errorf("Error setting username: %w", err)
	}

	fmt.Printf("Username: %s has been set.\n", cmd.Args[0])
	return nil
}
