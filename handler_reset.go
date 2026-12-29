package main

import (
	"context"
	"errors"
	"fmt"
	"os"
)

func handlerReset(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		return errors.New("no arguments expected to reset command")
	}
	err := s.db.Reset(context.Background())
	if err != nil {
		fmt.Printf("could not reset table\n")
		fmt.Printf("%v\n", err)
		os.Exit(1)
	} else {

		fmt.Printf("reset USERS complete\n")
		os.Exit(0)
	}
	return nil
}
