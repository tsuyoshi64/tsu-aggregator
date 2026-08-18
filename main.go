package main

import (
	"fmt"
	"log"

	"github.com/tsuyoshi64/tsu-aggregator/internal/config"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("Error handling initial config: %v", err)
	}

	err = cfg.SetUser("tsuyoshi64")
	if err != nil {
		log.Fatalf("Error setting username: %v", err)
	}

	updatedCfg, err := config.Read()
	if err != nil {
		log.Fatalf("Error handling the updated config file: %v", err)
	}

	fmt.Printf("Database URL: %s\n", updatedCfg.DbUrl)
	fmt.Printf("Current Username: %s\n", updatedCfg.CurrentUsername)
}
