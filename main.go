package main

import (
	"blogAggregator/internal/config"
	"blogAggregator/internal/database"
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"os"
)

func main() {

	app := App{
		Config: config.Read(),
	}
	db, err := sql.Open("postgres", app.Config.DBUrl)

	if err != nil {
		fmt.Println("error connecting to db - " + err.Error())
		return
	}

	app.db = database.New(db)

	commands := Commands{
		list: make(map[string]func(app *App, command Command) error),
	}

	commands.register("login", loginHandler)
	commands.register("register", registerHandler)
	commands.register("reset", resetHandler)
	commands.register("users", usersHandler)
	commands.register("agg", aggHandler)
	commands.register("addfeed", middlewareLoggedIn(addFeedHandler))
	commands.register("feeds", feedsHandler)
	commands.register("follow", middlewareLoggedIn(followHandler))
	commands.register("unfollow", middlewareLoggedIn(unfollowHandler))
	commands.register("following", middlewareLoggedIn(followingHandler))
	commands.register("browse", middlewareLoggedIn(browseHandler))

	cmd := os.Args

	if len(cmd) < 2 {
		fmt.Println("Unknown command")
		os.Exit(1)
	}

	command := Command{Name: cmd[1], Args: cmd[2:]}

	err = commands.run(&app, command)

	if err != nil {
		fmt.Printf("Error executing %s command: %s\n", command.Name, err.Error())
		os.Exit(1)
	}
}
