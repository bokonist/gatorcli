package main

import (
	"context"
	"errors"
	"fmt"
	"gator/internal/config"
	"gator/internal/database"
	"time"

	"github.com/google/uuid"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("no username provided. expects a username as argument")
	} else if len(cmd.args) > 1 {
		return errors.New("expects a single username as argument")
	}
	_, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	err = s.config.SetUser(cmd.args[0])
	HandleError(err)
	fmt.Printf("Username has been set to %v\n", cmd.args[0])
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("no username provided. expects a username as argument")
	} else if len(cmd.args) > 1 {
		return errors.New("expects a single username as argument")
	}
	user := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
	}
	_, err := s.db.CreateUser(context.Background(), user)
	HandleError(err)
	err = s.config.SetUser(cmd.args[0])
	HandleError(err)
	fmt.Printf("Username has been set to %v\n", cmd.args[0])
	return nil
}

func handlerList(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return errors.New("no arguments expected to list users command")
	}
	dbUsers, err := s.db.GetUsers(context.Background())
	HandleError(err)

	currentUser, _ := config.Read()
	current := ""
	for _, user := range dbUsers {
		if user.Name == currentUser.Username {
			current = "(current)"
		}
		fmt.Printf("* %v %s\n", user.Name, current)
		current = ""
	}
	return nil
}
