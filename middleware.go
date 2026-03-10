package main

import (
	"blogAggregator/internal/database"
	"context"
)

func middlewareLoggedIn(handler func(a *App, cmd Command, user database.User) error) func(*App, Command) error {
	return func(a *App, command Command) error {
		user, err := a.db.GetUser(context.Background(), a.Config.CurrentUserName)

		if err != nil {
			return err
		}

		return handler(a, command, user)
	}
}
