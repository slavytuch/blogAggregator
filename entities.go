package main

import (
	"blogAggregator/internal/config"
	"blogAggregator/internal/database"
	"errors"
)

type App struct {
	Config config.Config
	db     *database.Queries
}

type Command struct {
	Name string
	Args []string
}

type Commands struct {
	list map[string]func(app *App, command Command) error
}

func (c *Commands) run(app *App, cmd Command) error {
	target, ok := c.list[cmd.Name]

	if !ok {
		return errors.New("unknown command " + cmd.Name)
	}

	return target(app, cmd)
}

func (c *Commands) register(name string, handler func(app *App, command Command) error) {
	c.list[name] = handler
}

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}
