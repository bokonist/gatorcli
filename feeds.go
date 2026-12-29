package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"
	"gator/internal/database"
	"html"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Generator   string    `xml:"generator"`
		Language    string    `xml:"language"`
		Items       []RSSItem `xml:"item"`
	} `xml:"channel"`
}
type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	PubDate     string `xml:"pubDate"`
	Guid        string `xml:"guid"`
	Description string `xml:"description"`
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, err
	}
	// req.Header.Set("Content-Type", "application/xml")
	req.Header.Set("User-Agent", "gator")

	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", res.StatusCode)
	}
	defer res.Body.Close()
	var data RSSFeed
	databytes, err := io.ReadAll(res.Body)

	if err != nil {
		return nil, err
	}
	err = xml.Unmarshal(databytes, &data)
	cleanData(&data)
	if err != nil {
		return nil, err
	}
	return &data, nil

}

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	HandleError(err)
	fmt.Printf("\n\nSCRAPING FEED : %v\n", feed.Name)
	rssfeed, err := fetchFeed(context.Background(), feed.Url)
	HandleError(err)

	timestamp := time.Now()
	markfeedInfo := database.MarkFeedFetchedParams{
		ID:            feed.ID,
		LastFetchedAt: nullTime(timestamp, true),
		UpdatedAt:     timestamp,
	}
	err = s.db.MarkFeedFetched(context.Background(), markfeedInfo)
	HandleError(err)

	// fmt.Printf("%v\n", rssfeed.Channel.Title)

	for i := range rssfeed.Channel.Items {
		fmt.Printf("%v\n", rssfeed.Channel.Items[i].Title)

		pubTime, err := parseTimestampFormats(rssfeed.Channel.Items[i].PubDate)
		HandleError(err)
		postInfo := database.CreatePostParams{

			ID:          uuid.New(),
			CreatedAt:   timestamp,
			UpdatedAt:   timestamp,
			Title:       nullString(rssfeed.Channel.Items[i].Title),
			Url:         nullString(rssfeed.Channel.Items[i].Link),
			Description: nullString(rssfeed.Channel.Items[i].Description),
			PublishedAt: pubTime,
			FeedID:      feed.ID,
		}
		_, err = s.db.CreatePost(context.Background(), postInfo)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" && pgErr.ConstraintName == "posts_url_key" {
				return nil
			} else {
				HandleError(err)
			}
		}
	}
	return nil
}

func cleanData(feed *RSSFeed) {
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	for i := range feed.Channel.Items {

		feed.Channel.Items[i].Title = html.UnescapeString(feed.Channel.Items[i].Title)
		feed.Channel.Items[i].Description = html.UnescapeString(feed.Channel.Items[i].Description)
	}
}

func nullTime(t time.Time, valid bool) sql.NullTime {
	return sql.NullTime{Time: t, Valid: valid}
}

func nullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: true}
}
func parseTimestampFormats(timestamp string) (sql.NullTime, error) {
	layouts := []string{
		time.RFC3339,
		time.RFC1123,
		time.RFC822,
		time.RFC1123Z,
	}
	for _, layout := range layouts {
		parsed, err := time.Parse(layout, timestamp)
		if err == nil {
			return nullTime(parsed, true), nil
		}
	}

	return nullTime(time.Time{}, false), errors.New("unknown time format")
}
