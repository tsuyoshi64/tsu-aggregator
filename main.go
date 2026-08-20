package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/tsuyoshi64/tsu-aggregator/internal/config"
	"github.com/tsuyoshi64/tsu-aggregator/internal/database"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error handling initial config: %v", err)
	}

	db, err := sql.Open("postgres", cfg.DbUrl)
	if err != nil {
		log.Fatal("Couldn't open a connection to the database")
	}
	dbQueries := database.New(db)

	cfgState := &state{
		db:  dbQueries,
		cfg: &cfg,
	}

	var cmds commands
	cmds.Map = make(map[string]func(*state, command) error)
	cmds.register("register", handlerRegister)
	cmds.register("login", handlerLogin)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerGetUsers)
	cmds.register("agg", hanlderAgg)
	cmds.register("feeds", handlerListfeeds)

	cmds.register("addfeed", middlewareLoggedIn(handlerAddfeed))
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	if len(os.Args) < 2 {
		log.Fatalf("usage: %s <command> <arguments>", os.Args[0])
	}

	cmd := command{
		Name: os.Args[1],
		Args: os.Args[2:],
	}

	err = cmds.run(cfgState, cmd)
	if err != nil {
		log.Fatalf("error: %v", err)
	}
}
