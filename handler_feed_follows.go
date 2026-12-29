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

func handlerFollowFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return errors.New("arguments expected to follow feeds command: url")
	}
	feedURL := cmd.args[0]

	feed, err := s.db.GetFeedId(context.Background(), feedURL)
	HandleError(err)
	currentUser, _ := config.Read()
	currentUserDbRecord, _ := s.db.GetUser(context.Background(), currentUser.Username)
	currentUserID := currentUserDbRecord.ID

	feedFollowInfo := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    currentUserID,
		FeedID:    feed.ID,
	}
	feedFollow, err := s.db.CreateFeedFollow(context.Background(), feedFollowInfo)
	HandleError(err)
	fmt.Printf("%v is now following %v\n", feedFollow.UserName, feedFollow.FeedName)

	return nil
}

func handlerUnfollowFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return errors.New("arguments expected to unfollow feeds command: url")
	}
	feedURL := cmd.args[0]

	feed, err := s.db.GetFeedId(context.Background(), feedURL)
	HandleError(err)

	feedUnfollowInfo := database.UnfollowFeedParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}
	_, err = s.db.UnfollowFeed(context.Background(), feedUnfollowInfo)
	HandleError(err)
	fmt.Printf("%v is now unfollowing %v\n", user.Name, feedURL)

	return nil
}
func handlerListFollowing(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 0 {
		return errors.New("no arguments expected to list following feeds command")
	}

	feedFollowList, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	HandleError(err)

	fmt.Printf("%v follows:\n", user.Name)
	for _, feedFollowInfo := range feedFollowList {
		fmt.Printf("- %v\n", feedFollowInfo.FeedName)
	}

	return nil
}
