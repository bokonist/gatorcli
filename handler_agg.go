package main

import (
	"errors"
	"fmt"
	"time"
)

func handlerAggregate(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return errors.New("arguments expected to aggregate command: time between reqs")
	}
	interval, err := time.ParseDuration(cmd.args[0])
	HandleError(err)

	ticker := time.NewTicker(interval)
	fmt.Printf("Collecting feeds every %v", interval)
	for ; ; <-ticker.C {
		err = scrapeFeeds(s)
		HandleError(err)
	}

	return nil
}
