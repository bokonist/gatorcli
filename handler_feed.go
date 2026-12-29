package main

import (
	"context"
	"errors"
	"fmt"
	"gator/internal/database"
	"github.com/google/uuid"
	"time"
)

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 2 {
		return errors.New("arguments expected to add feed command: name and url")
	}

	feedName := cmd.args[0]
	feedURL := cmd.args[1]
	feed := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      feedName,
		Url:       feedURL,
		UserID:    user.ID,
	}
	dbFeed, err := s.db.CreateFeed(context.Background(), feed)
	// fmt.Printf("%+v\n", dbFeed)
	HandleError(err)
	feedFollowInfo := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    dbFeed.ID,
	}
	_, err = s.db.CreateFeedFollow(context.Background(), feedFollowInfo)
	HandleError(err)

	return nil
}

func handlerListFeeds(s *state, cmd command) error {

	if len(cmd.args) != 0 {
		return errors.New("no arguments expected to list feeds command")
	}

	feeds, err := s.db.GetFeeds(context.Background())
	for _, feed := range feeds {

		fmt.Printf("%v\n", feed.FeedName)
		fmt.Printf("%v\n", feed.FeedUrl)
		fmt.Printf("%v\n", feed.UserName.String)
	}
	HandleError(err)

	return nil
}
