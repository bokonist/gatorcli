package main

/*
Update the main function to:

	Read the config file.

	Set the current user to "lane" (actually, you should use your name instead) and update the config file on disk.

	Read the config file again and print the contents of the config struct to the terminal.
*/

import (
	"database/sql"
	"fmt"
	"gator/internal/config"
	"gator/internal/database"
	_ "github.com/lib/pq"
	"log"
	"os"
)

type state struct {
	config *config.Config
	db     *database.Queries
}

func HandleError(err error) {
	if err != nil {
		fmt.Printf("error: %v\n", err)
		log.Fatal(err)
	} else {
		return
	}
}

func main() {
	cfg, err := config.Read()
	HandleError(err)

	// cfgJson, err := json.Marshal(cfg)
	// HandleError(err)
	// fmt.Printf("%v\n", string(cfgJson))

	myState := state{
		config: &cfg,
	}

	//connect to db
	db, err := sql.Open("postgres", myState.config.DBURL)
	myState.db = database.New(db)
	HandleError(err)

	cmds := commands{
		commandMap: make(map[string]func(*state, command) error),
	}

	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerList)
	cmds.register("agg", handlerAggregate)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerListFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollowFeed))
	cmds.register("following", middlewareLoggedIn(handlerListFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollowFeed))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	if len(os.Args) < 2 {
		fmt.Printf("No commands/arguments supplied. Needs at least 1.")
		log.Fatal()
	}
	passedCommand := os.Args[1]
	passedArgs := os.Args[2:]

	// fmt.Printf("c;%v -- arg:%v\n", passedCommand, passedArgs)
	myCommand := command{name: passedCommand, args: passedArgs}

	err = cmds.run(&myState, myCommand)
	HandleError(err)
}
