package main

import (
	"blogAggregator/internal/database"
	"context"
	"encoding/xml"
	"fmt"
	"github.com/google/uuid"
	"html"
	"io"
	"net/http"
	"time"
)

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	request, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)

	if err != nil {
		return nil, err
	}

	request.Header.Set("User-Agent", "gator")

	client := http.Client{}

	resp, err := client.Do(request)

	if err != nil {
		return nil, err
	}

	var result RSSFeed
	data, err := io.ReadAll(resp.Body)

	if err != nil {
		return nil, err
	}

	err = xml.Unmarshal(data, &result)

	if err != nil {
		return nil, err
	}

	result.Channel.Title = html.UnescapeString(result.Channel.Title)
	result.Channel.Description = html.UnescapeString(result.Channel.Description)

	for _, i := range result.Channel.Item {
		i.Title = html.UnescapeString(i.Title)
		i.Description = html.UnescapeString(i.Description)
	}

	return &result, nil
}

func scrapeFeeds(a *App, ctx context.Context, interval time.Duration) error {
	fmt.Println("Collecting feeds every " + interval.String())
	ticker := time.NewTicker(interval)
	for ; ; <-ticker.C {
		feed, err := a.db.GetNextFeedToFetch(ctx)

		if err != nil {
			return err
		}

		pFeed, err := fetchFeed(ctx, feed.Url)

		if err != nil {
			return err
		}

		err = a.db.MarkFeedFetched(ctx, feed.ID)

		if err != nil {
			return err
		}

		for _, pI := range pFeed.Channel.Item {
			pDate, err := time.Parse("Mon, 02 Jan 2006 15:04:05 -0700", pI.PubDate)

			if err != nil {
				fmt.Println("Error parsing pub date: " + err.Error())
			}

			_, err = a.db.CreatePost(ctx, database.CreatePostParams{
				ID:          uuid.New(),
				Title:       pI.Title,
				Url:         pI.Link,
				Description: pI.Description,
				PublishedAt: pDate,
				FeedID:      feed.ID,
			})

			if err != nil {
				fmt.Println("Error parsing post: " + err.Error())
			}
		}

		fmt.Printf("Feed %s (%s) is parsed\n", feed.Name, feed.Url)
	}
}
