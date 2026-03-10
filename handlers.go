package main

import (
	"blogAggregator/internal/database"
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"strconv"
	"time"
)

func loginHandler(a *App, cmd Command) error {
	if len(cmd.Args) != 1 {
		return errors.New("invalid arguments, expect only \"name\"")
	}

	username := cmd.Args[0]

	if _, err := a.db.GetUser(context.Background(), username); err != nil {
		return err
	}

	err := a.Config.SetUser(cmd.Args[0])

	if err != nil {
		return err
	}

	fmt.Printf("Username %s has been set\n", cmd.Args[0])

	return nil
}

func registerHandler(a *App, cmd Command) error {
	if len(cmd.Args) != 1 {
		return errors.New("invalid arguments, expect only \"name\"")
	}
	username := cmd.Args[0]

	if _, err := a.db.GetUser(context.Background(), username); err == nil {
		return errors.New("user already exists")
	}

	_, err := a.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Args[0],
	})

	if err != nil {
		return err
	}

	fmt.Printf("Username %s has been registered\n", cmd.Args[0])

	return a.Config.SetUser(username)
}

func resetHandler(a *App, cmd Command) error {
	return a.db.ResetUsers(context.Background())
}

func usersHandler(a *App, cmd Command) error {
	userList, err := a.db.GetUsers(context.Background())

	if err != nil {
		return err
	}

	if len(userList) == 0 {
		fmt.Println("User list is empty, duh")
		return nil
	}

	for _, u := range userList {
		name := u.Name

		if a.Config.CurrentUserName == name {
			name += " (current)"
		}

		fmt.Printf("* %s\n", name)
	}

	return nil
}

func aggHandler(a *App, cmd Command) error {
	if len(cmd.Args) != 1 {
		return errors.New("expecting exactly 1 param - interval between parses")
	}

	durr, err := time.ParseDuration(cmd.Args[0])

	if err != nil {
		return err
	}

	return scrapeFeeds(a, context.Background(), durr)
}

func addFeedHandler(a *App, cmd Command, user database.User) error {
	if len(cmd.Args) != 2 {
		return errors.New("expecting exactly 2 params - name and link")
	}

	feed, err := a.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:     uuid.New(),
		Name:   cmd.Args[0],
		Url:    cmd.Args[1],
		UserID: user.ID,
	})

	if err != nil {
		return err
	}

	err = a.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:     uuid.New(),
		UserID: user.ID,
		FeedID: feed.ID,
	})

	if err != nil {
		return err
	}

	fmt.Printf("Feed %s (%s) successfully created\n", feed.Name, feed.Url)

	return nil
}

func feedsHandler(a *App, cmd Command) error {
	feedList, err := a.db.GetFeeds(context.Background())

	if err != nil {
		return err
	}

	for _, f := range feedList {
		fmt.Printf("%s : %s by %s\n", f.Name, f.Url, f.Username)
	}

	return nil
}

func followHandler(a *App, cmd Command, user database.User) error {
	if len(cmd.Args) != 1 {
		return errors.New("expecting only 1 argument - url")
	}
	ctx := context.Background()
	feed, err := a.db.GetFeedByUrl(ctx, cmd.Args[0])

	if err != nil {
		return err
	}

	return a.db.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
		ID:     uuid.New(),
		UserID: user.ID,
		FeedID: feed.ID,
	})
}

func followingHandler(a *App, cmd Command, user database.User) error {
	feedList, err := a.db.GetFeedFollowsForUser(context.Background(), user.ID)

	if err != nil {
		return err
	}

	for _, f := range feedList {
		fmt.Printf("%s : %s by %s\n", f.Name, f.Url, f.Username)
	}

	return nil
}

func unfollowHandler(a *App, cmd Command, user database.User) error {
	if len(cmd.Args) != 1 {
		return errors.New("required only 1 argument - url")
	}

	return a.db.DeleteFeedFollowByUrl(context.Background(), database.DeleteFeedFollowByUrlParams{
		UserID: user.ID,
		Url:    cmd.Args[0],
	})
}

func browseHandler(a *App, cmd Command, user database.User) error {
	limit := 2
	var err error

	if len(cmd.Args) == 1 {
		limit, err = strconv.Atoi(cmd.Args[0])

		if err != nil {
			return err
		}
	}

	postList, err := a.db.GetPosts(context.Background(), database.GetPostsParams{
		ID:    user.ID,
		Limit: int32(limit),
	})

	if err != nil {
		return err
	}

	for _, p := range postList {
		fmt.Println(p)
	}

	return nil
}
