package main

import (
	"database/sql"
	"log"
	"os"

	"example.com/gator/internal/config"
	"example.com/gator/internal/database"
	_ "github.com/lib/pq"
)

type state struct {
	config *config.Config
	db     *database.Queries
}

func main() {
	appConfig, err := config.Read()

	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	db, err := sql.Open("postgres", appConfig.DbUrl)
	if err != nil {
		log.Fatalf("error connecting to db: %v", err)
	}
	defer db.Close()
	dbQueries := database.New(db)

	state := state{
		config: &appConfig,
		db:     dbQueries,
	}

	commands := commands{
		list: make(commandsList),
	}

	commands.register("login", handlerLogin)
	commands.register("register", handlerRegister)
	commands.register("reset", handlerReset)
	commands.register("users", handlerUsers)
	commands.register("agg", handlerAgg)
	commands.register("feeds", handlerFeeds)
	commands.register("follow", middlewareLoggedIn(handlerFollow))
	commands.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	commands.register("following", middlewareLoggedIn(handlerFollowing))
	commands.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	commands.register("browse", middlewareLoggedIn(handlerBrowse))

	args := os.Args

	if len(args) < 2 {
		log.Fatal("Usage: cli <command> [args...]")
	}

	commandName := args[1]
	commandArgs := args[2:]

	command := command{
		Name: commandName,
		Args: commandArgs,
	}

	err = commands.run(&state, command)

	if err != nil {
		log.Fatal(err)
	}
}
