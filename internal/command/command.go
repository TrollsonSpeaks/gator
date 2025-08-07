package command

import (
	"context"
	"database/sql"
	"encoding/xml"
	"html"
	"io"
	"net/http"
	"strings"
	"strconv"
	"errors"
	"log"
	"os"
	"time"
	"github.com/google/uuid"
	"fmt"
	"github.com/TrollsonSpeaks/gator/internal/config"
	"github.com/TrollsonSpeaks/gator/internal/database"
)

type State struct {
	DB     *database.Queries
	Config *config.Config
}

type Command struct {
	Name  string
	Args  []string
}

type Commands struct {
	Handlers map[string]func(*State, Command) error
}

type RSSFeed struct {
	Channel struct {
		Title       string `xml:"title"`
		Description string `xml:"description"`
		Items       []struct {
			Title       string `xml:"title"`
			Description string `xml:"description"`
			Link        string `xml:"link"`
			PubDate     string `xml:"pubDate"`
		} `xml:"item"`
	} `xml:"channel"`
}

func (c *Commands) Register(name string, handler func(*State, Command) error) {
	c.Handlers[name] = handler
}

func (c *Commands) Run(s * State, cmd Command) error {
	handler, ok := c.Handlers[cmd.Name]
	if !ok {
		return fmt.Errorf("unknown command: %s", cmd.Name)
	}
	return handler(s, cmd)
}

func HandlerLogin(s *State, cmd Command) error {
	if len(cmd.Args) < 1 {
		fmt.Fprintln(os.Stderr, "Error: username is required")
		os.Exit(1)
	}

	name := cmd.Args[0]

	user, err := s.DB.GetUser(context.Background(), name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			fmt.Fprintln(os.Stderr, "Error: user does not exist")
			os.Exit(1)
		}
		return fmt.Errorf("could not get user: %w", err)
	}

	if err := s.Config.SetUser(user.Name); err != nil {
		return fmt.Errorf("failed to set user: %w", err)
	}
	 
	fmt.Printf("Logged in as %s\n", user.Name)
	return nil
}

func HandlerRegister(s *State, cmd Command) error {
	if len(cmd.Args) < 1 {
		fmt.Fprintln(os.Stderr, "Error: username is required")
		os.Exit(1)
	}

	name := cmd.Args[0]

	_, err := s.DB.GetUser(context.Background(), name)
	if err == nil {
		fmt.Fprintln(os.Stderr, "Error: user already exists")
		os.Exit(1)
	}

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("could not check user existence: %w", err)
	}

	id := uuid.New()
	now := time.Now()

	newUser, err := s.DB.CreateUser(context.Background(), database.CreateUserParams {
		ID:         id,
		CreatedAt:  now,
		UpdatedAt:  now,
		Name:       name,
	})
	if err != nil {
		return fmt.Errorf("could not create user: %w", err)
	}

	if err := s.Config.SetUser(name); err != nil {
		return fmt.Errorf("failed to set user: %w", err)
	}

	fmt.Printf("User %s registered successfully!\n", name)
	log.Printf("User created: %+v\n", newUser)

	return nil
}

func HandlerReset(s *State, cmd Command) error {
	if err := s.DB.DeleteAllUsers(context.Background())
	err != nil {
		fmt.Fprintln(os.Stderr, "Error: failed to reset database:", err)
		os.Exit(1)
	}

	fmt.Println("All users deleted. Database reset.")
	return nil
}

func HandlerListUsers(s *State, cmd Command) error {
	users, err := s.DB.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get users: %w", err)
	}

	for _, user := range users {
		if user.Name == s.Config.CurrentUserName {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}
	return nil
}

func HandlerAgg(s *State, cmd Command) error {
	args := cmd.Args
	if len(args) < 1 {
		return fmt.Errorf("usage: agg 10s")
	}

	timeBetweenRequests, err := time.ParseDuration(args[0])
	if err != nil {
		return fmt.Errorf("invalid duration: %w", err)
	}

	fmt.Printf("Collecting feeds every %s...\n", timeBetweenRequests)

	ticker := time.NewTicker(timeBetweenRequests)
	defer ticker.Stop()

	scrapeFeeds(s)

	for range ticker.C {
		scrapeFeeds(s)
	}

	return nil
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "gator")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var feed RSSFeed
	if err := xml.Unmarshal(data, &feed); err != nil {
		return nil, err
	}

	unescapeFeed(&feed)
	return &feed, nil
}

func unescapeFeed(f *RSSFeed) {
	f.Channel.Title = html.UnescapeString(f.Channel.Title)
	f.Channel.Description = html.UnescapeString(f.Channel.Description)

	for i := range f.Channel.Items {
		f.Channel.Items[i].Title = html.UnescapeString(f.Channel.Items[i].Title)
		f.Channel.Items[i].Description = html.UnescapeString(f.Channel.Items[i].Description)
	}
}

func HandlerAddFeed(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: addfeed <name> <url>")
		os.Exit(1)
	}

	name := cmd.Args[0]
	url := cmd.Args[1]

	now := time.Now()
	id := uuid.New()

	feed, err := s.DB.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:         id,
		CreatedAt:  now,
		UpdatedAt:  now,
		Name:       name,
		Url:        url,
		UserID:     user.ID,
	})
	if err != nil {
		return fmt.Errorf("could not create feed: %w", err)
	}

	_, err = s.DB.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:         uuid.New(),
		CreatedAt:  now,
		UpdatedAt:  now,
		UserID:     user.ID,
		FeedID:     feed.ID,
	})
	if err != nil {
		return fmt.Errorf("failed to follow newly created feed: %w", err)
	}

	fmt.Println("Feed created:")
	fmt.Printf("Name: %s\nURL: %s\nUser: %s\n", feed.Name, feed.Url, s.Config.CurrentUserName)
	return nil
}

func HandlerListFeeds(s *State, cmd Command) error {
	feeds, err := s.DB.ListFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("failed to list feeds: %w", err)
	}

	for _, f := range feeds {
		fmt.Printf("Feed: %s\n", f.FeedName)
		fmt.Printf("URL: %s\n", f.FeedUrl)
		fmt.Printf("Added by: %s\n\n", f.Username)
	}

	return nil
}

func HandlerFollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: follow <feed-url>")
		os.Exit(1)
	}
	feedURL := cmd.Args[0]

	feed, err := s.DB.GetFeedByUrl(context.Background(), feedURL)
	if err != nil {
		return fmt.Errorf("could not find feed with that URL: %w", err)
	}

	now := time.Now()
	id := uuid.New()

	follow, err := s.DB.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        id,
		CreatedAt: now,
		UpdatedAt: now,
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return fmt.Errorf("could not follow feed: %w", err)
	}

	fmt.Printf("%s is now following feed: %s\n", follow.UserName, follow.FeedName)
	return nil
}

func HandlerFollowing(s *State, cmd Command, user database.User) error {

	follows, err := s.DB.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	fmt.Printf("%s is following:\n", user.Name)
	for _, f := range follows {
		fmt.Printf("* %s\n", f.FeedName)
	}
	
	return nil
}

func MiddlewareLoggedIn(
	handler func(s *State, cmd Command, user database.User) error,
) func(s *State, cmd Command) error {
	return func(s *State, cmd Command) error {
		if s.Config.CurrentUserName == "" {
			return fmt.Errorf("no user is currently logged in")
		}

		user, err := s.DB.GetUserByName(context.Background(), s.Config.CurrentUserName)
		if err != nil {
			return fmt.Errorf("could not fetch user: %w", err)
		}

		return handler(s, cmd, user)
	}
}

func HandlerUnfollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: unfollow <feed-url>")
		os.Exit(1)
	}

	feedURL := cmd.Args[0]

	err := s.DB.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: user.ID,
		Url:    feedURL,
	})
	if err != nil {
		return fmt.Errorf("could not unfollow feed: %w", err)
	}

	fmt.Printf("You have unfollowed: %s\n", feedURL)
	return nil
}
	
func scrapeFeeds(s *State) {
	ctx := context.Background()

	feed, err := s.DB.GetNextFeedToFetch(ctx)
	if err != nil {
		log.Printf("could not get next feed: %v", err)
		return
	}

	err = s.DB.MarkFeedFetched(ctx, feed.ID)
	if err != nil {
		log.Printf("could not mark feed fetched: %v", err)
		return
	}

	rss, err := fetchFeed(ctx, feed.Url)
	if err != nil {
		log.Printf("could not fetch feed: %v", err)
		return
	}

	for _, item := range rss.Channel.Items {
		publishedAt, err := time.Parse(time.RFC1123Z, item.PubDate)
		if err != nil {
			log.Printf("skipping post with bad date: %v", err)
			continue
		}

		post := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       sql.NullString{String: item.Title, Valid: true},
			Url:         item.Link,
			Description: sql.NullString{String: item.Description, Valid: true},
			PublishedAt: sql.NullTime{Time: publishedAt, Valid: true},
			FeedID:      uuid.NullUUID{UUID: feed.ID, Valid: true},
		}

		_, err = s.DB.CreatePost(ctx, post)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key") {
				continue
			}
			log.Printf("failed to insert post: %v", err)
		}
	}
}

func HandlerBrowse(s *State, cmd Command, user database.User) error {
	limit := int32(2)

	if len(cmd.Args) >= 1 {
		parsedLimit, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			return fmt.Errorf("invalid limit: %w", err)
		}
		limit = int32(parsedLimit)
	}
	ctx := context.Background()

	posts, err := s.DB.GetPostsForUser(ctx, database.GetPostsForUserParams{
		UserID:   user.ID,
		Limit:    limit,
	})
	
	if err != nil {
		return fmt.Errorf("error getting posts: %w", err)
	}

	for _, post := range posts {
		fmt.Printf("%s\n", post.Title)
		fmt.Printf("%s\n", post.Url)
		fmt.Printf("%s\n", post.Description)
		if post.PublishedAt.Valid {
			fmt.Printf("%s\n", post.PublishedAt.Time.Format(time.RFC1123))
		}
		fmt.Printf("From: %s\n", post.FeedName)
		fmt.Println("------------------------------------------------")
	}

	return nil
}
