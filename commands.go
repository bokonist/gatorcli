package main

import (
	"errors"
)

// import "fmt"

type command struct {
	name string
	args []string
}

type commands struct {
	commandMap map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	// fmt.Printf("running state: %v", s.commands)
	// tbd write function
	handler, ok := c.commandMap[cmd.name]
	if !ok {
		return errors.New("no such command exists")
	}
	err := handler(s, cmd)
	return err
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.commandMap[name] = f
}
