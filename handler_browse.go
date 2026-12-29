package main

import (
	"context"
	"errors"
	"fmt"
	"gator/internal/database"
	"strconv"
	"time"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	var err error
	if len(cmd.args) == 1 {
		limit, err = strconv.Atoi(cmd.args[0])
		if err != nil {
			limit = 2
		}
	} else if len(cmd.args) > 1 {
		return errors.New("browse expects a single limit as argument")
	}
	getPostsInfo := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	}
	posts, err := s.db.GetPostsForUser(context.Background(), getPostsInfo)
	HandleError(err)
	for _, post := range posts {
		fmt.Printf("Title: %v\n", post.Title.String)
		fmt.Printf("Published: %v\n", post.PublishedAt.Time.Format(time.RFC1123))
		fmt.Printf("Description: %v\n", post.Description.String)
	}
	return nil
}
