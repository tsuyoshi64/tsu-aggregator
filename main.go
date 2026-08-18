package main

import (
	"log"
	"os"

	"github.com/tsuyoshi64/tsu-aggregator/internal/config"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error handling initial config: %v", err)
	}

	cfgState := &state{cfg: &cfg}

	var cmds commands
	cmds.Map = make(map[string]func(*state, command) error)
	cmds.register("login", handlerLogin)

	if len(os.Args) < 2 {
		log.Fatalf("usage: %s <command> <arguments>", os.Args[0])
	}

	cmd := command{
		Name: os.Args[1],
		Args: os.Args[2:],
	}

	err = cmds.run(cfgState, cmd)
	if err != nil {
		log.Fatalf("invalid command: %v", err)
	}
}
