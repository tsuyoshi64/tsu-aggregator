package main

import (
	"errors"

	"github.com/tsuyoshi64/tsu-aggregator/internal/config"
	"github.com/tsuyoshi64/tsu-aggregator/internal/database"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

type command struct {
	Name string
	Args []string
}

type commands struct {
	Map map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	runCommand, exists := c.Map[cmd.Name]
	if !exists {
		return errors.New("Invalid command")
	}

	return runCommand(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.Map[name] = f
}
