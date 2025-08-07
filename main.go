
package main

import _ "github.com/lib/pq"

import (
	"fmt"
	"log"
	"os"
	"database/sql"

	"github.com/TrollsonSpeaks/gator/internal/config"
	"github.com/TrollsonSpeaks/gator/internal/command"
	"github.com/TrollsonSpeaks/gator/internal/database"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("Error reading config: %v", err)
	}

	db, err := sql.Open("postgres", cfg.DBUrl)
	if err != nil {
		log.Fatalf("Error reading config: %v", err)
	}

	queries := database.New(db)

	s := &command.State{
		DB:     queries,
		Config: &cfg,
	}

	cmds := command.Commands{
		Handlers: make(map[string]func(*command.State, command.Command) error), 
	}
	cmds.Register("login", command.HandlerLogin)
	cmds.Register("register", command.HandlerRegister)
	cmds.Register("reset", command.HandlerReset)
	cmds.Register("users", command.HandlerListUsers)
	cmds.Register("agg", command.HandlerAgg)
	cmds.Register("addfeed", command.MiddlewareLoggedIn(command.HandlerAddFeed))
	cmds.Register("feeds", command.HandlerListFeeds)
	cmds.Register("follow", command.MiddlewareLoggedIn(command.HandlerFollow))
	cmds.Register("following", command.MiddlewareLoggedIn(command.HandlerFollowing))
	cmds.Register("unfollow", command.MiddlewareLoggedIn(command.HandlerUnfollow))
	cmds.Register("browse", command.MiddlewareLoggedIn(command.HandlerBrowse))

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Error: not enough arguments")
		os.Exit(1)
	}

	cmd := command.Command{
		Name: os.Args[1],
		Args: os.Args[2:],
	}

	if err := cmds.Run(s, cmd); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
