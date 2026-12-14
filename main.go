package main

import (
	"fmt"
	"os"
	"database/sql"
	"time"
	"context"
	"encoding/xml"
	"net/http"
	"html"
	"io"
	"errors"
	"flag"
	"strings"
	"strconv"
	"golang.org/x/term"

	"gulp/internal/config"
	"gulp/internal/database"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

type navAction int

const (
	navNone navAction = iota // unrecognized key is pressed
	navNext
	navPrev
	navQuit
)

func readNavKey() (navAction, error) {
	// Get file descriptor
	fd := int(os.Stdin.Fd())	// value initially returned as a uintptr
	oldState, err := term.MakeRaw(fd)	// Save copy of terminal settings before switch to raw mode
	if err != nil {
		return navQuit, err
	}
	defer term.Restore(fd, oldState) // Restore cooked mode terminal settings

	// Read key press
	buf := make([]byte, 3) 	// Create empty container of 3 bytes (due to potential arrow keys)
	n, err := os.Stdin.Read(buf)
	if err != nil {
		return navQuit, err
	}

	// Detect arrow keys: ESC [ C (right) and ESC [ D (left)
	if n == 3 && buf[0] == 27 && buf[11] == '[' { // Check for 3-byte escape sequence
		switch buf[2] {
		case 'C':
			return navNext, nil
		case 'D':
			return navPrev, nil
		}
		return navNone, nil
	}

	// Detect single character keys for pagination
	switch buf[0] {
	case '>', '.', 'n':
		return navNext, nil
	case '<', ',' , 'p':
		return navPrev, nil
	case 'q', 27, 3, 4: // keys: q, Esc, Ctrl-C, Ctrl-D
		return navQuit, nil
	}
	return navNone, nil

}

func main() {
	configStruct, err := config.Read()
	if err != nil {
		return
	}
	// Load database URL.
	db, err := sql.Open("postgres", configStruct.DBURL)
	// Create database queries.
	dbQueries := database.New(db)

	// Store config struct and db queries.
	s := state { 
		cfg: &configStruct,
		db: dbQueries,
	}
	cmds := commands { commandsMap: make(map[string]func(*state, command) error) }	// initialize map of handler functions within the new instance

	// Register handlers.
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerGetUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	// Get command line args.
	args := os.Args
	if len(args) < 2 {
		fmt.Println("Please enter at least 2 arguments")
		os.Exit(1)
	}

	// Split command line argments into name and additional arguments.
	n := args[1]	// First argument is automatically the program name.
	others := args[2:]
	cmd := command {
		name: n,
		arguments: others,
	}

	// Run command and print errors if applicable.
	err = cmds.run(&s, cmd)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

type state struct {
	cfg *config.Config
	db *database.Queries
}

type command struct {
	name string
	arguments []string
}

// maps commands to functions
type commands struct {
	commandsMap map[string]func(*state, command) error
}

// Logs user in if provided username found in database.
func handlerLogin(s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return errors.New("login: expects one argument <username>")
	}

	username := cmd.arguments[0]
	
	// Check if username exists
	_, err := s.db.GetUser(context.Background(), username)
	if err != nil {
		return errors.New("user does not exist")
	}

	// Login
	s.cfg.SetUser(username)

	fmt.Println("username has been set")
	return nil
}

// Creates a new user and logs into the account. Username must not already exist.
func handlerRegister(s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return errors.New("register: expects one argument <username>")
	}

	username := cmd.arguments[0]

	// Check if user already exists
	_, err := s.db.GetUser(context.Background(), username)
	if err == nil {
		return errors.New("this user already exists")
	}

	_, err = s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID: uuid.New(), 
		CreatedAt: time.Now(), 
		UpdatedAt: time.Now(), 
		Name: username,
	})
	if err != nil {
		return err
	}
	
	// Login
	err = s.cfg.SetUser(username)
	if err != nil {
		return err
	}

	fmt.Println("user created")	
	return nil
}

// Deletes all existing entries in the users database
func handlerReset(s *state, cmd command) error {
	if len(cmd.arguments) > 0 {
		return errors.New("reset: expects zero arguments")
	}

	err := s.db.Reset(context.Background())
	if err != nil {
		return err
	}

	return nil
}

// Prints name of all existing users
func handlerGetUsers(s *state, cmd command) error {
	if len(cmd.arguments) > 0 {
		return errors.New("users: expects zero arguments")
	}

	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}

	for _, user := range users {
		if user.Name == s.cfg.CurrentUserName {
			fmt.Printf("* %s (current) \n", user.Name)
		} else {
			fmt.Printf("* %s \n", user.Name)
		}
	}

	return nil
}

// Finds and runs function corresponding with provided command.
func (c *commands) run(s *state, cmd command) error {
	function, ok := c.commandsMap[cmd.name]

	if ok {
		err := function(s, cmd)
		if err != nil {
			return err
		}
	} else {
		return errors.New("command not found")
	}

	return nil
}

// Adds a command to the command registry
func (c *commands) register(name string, f func(*state, command) error) {
	c.commandsMap[name] = f
}

type RSSFeed struct {
	Channel struct {
		Title string `xml:"title"`
		Link string `xml:"link"`
		Description string `xml:"description"`
		Item []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title string `xml:"title"`
	Link string `xml:"link"`
	Description string `xml:"description"`
	PubDate string `xml:"pubDate"`
}


// Downloads RSS feed at feedURL and parses it into a RSSFeed object. Decodes escaped HTML entities for readability.
func fetchFeed (ctx context.Context, feedURL string) (*RSSFeed, error) {
	// Construct request.
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return &RSSFeed{}, errors.New("error building request")
	}
	req.Header.Set("User-Agent", "gulp")

	// Send request.
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return &RSSFeed{}, errors.New("error sending request")
	}

	// Process response.
	content, err := io.ReadAll(resp.Body)
	if err != nil{ 
		return &RSSFeed{}, errors.New("error reading response stream")
	}
	result := &RSSFeed{}
	err = xml.Unmarshal(content, result)
	if err != nil {
		return &RSSFeed{}, errors.New("error unmarshalling XML")
	}

	// Decode escaped HTML entities.
	result.Channel.Title = html.UnescapeString(result.Channel.Title)
	result.Channel.Description = html.UnescapeString(result.Channel.Description)
	items := result.Channel.Item
	for i, _ := range(items) {
		items[i].Title = html.UnescapeString(items[i].Title)
		items[i].Description = html.UnescapeString(items[i].Description)
	}
 
	return result, nil
}

// Aggregate feeds at provided interval. Prints resulting feeds.
func handlerAgg (s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return errors.New("agg: expects 1 argument <duration> (e.g. 30s, 5m, 1h30m; units: ns, us, ms, s, m, h)")
	}

	// Extract and parse the provided time between requests
	duration := cmd.arguments[0]
	fmt.Printf("Collecting feeds every %s\n", duration)
	parsedDuration, err := time.ParseDuration(duration)
	if err != nil {
		return err
	}

	ticker := time.NewTicker(parsedDuration)
	for ; ; <-ticker.C {
		err := aggregation(s)
		if err != nil {
			fmt.Println("aggregation error:", err)
		}
	}

	result, err := fetchFeed(context.Background(), "https://news.ycombinator.com/rss")
	if err != nil {
		return err
	}

	fmt.Println(result)
	return nil
}

// Fetches feed, saves its posts to the posts database, and prints its posts.
func aggregation(s *state) error {
	// Get next feed and mark as fetched
	nextFeed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	err = s.db.MarkFeedFetched(context.Background(), nextFeed.ID)
	if err != nil {
		return err
	}

	// Fetch next feed 
	result, err := fetchFeed(context.Background(), nextFeed.Url)
	if err != nil {
		return err
	}

	// Get feed info from database
	feed, err := s.db.GetFeedFromUrl(context.Background(), nextFeed.Url)
	if err != nil {
		return err
	}

	// Save posts on feed to database
	for _, item := range result.Channel.Item {
		// Handle different formats for published_at. Fall back to time.Now() if parsing fails
		publishedAt, err := time.Parse(time.RFC1123Z, item.PubDate)
		if err != nil {
			publishedAt = time.Now()
		}
	
		post, err := s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID: uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Title: item.Title,
			Url: item.Link,
			Description: item.Description,
			PublishedAt: publishedAt,
			FeedID: feed.ID,
		})
		if err != nil {
			// Ignore 'URL exists' errors 
			var pqErr *pq.Error
			if errors.As(err, &pqErr) && pqErr.Code == "23505" { // unwrap err into a *pq.Error and check against PGSQL code for unique violation
				// ignore
				continue
			} else {
				// log all other errors
				return err
			}
		}

		fmt.Println("Post saved to database")
		fmt.Println(post)
	}
	return nil
}

// Registers/creates a feed for a user. Users automatically follow the feeds they create.
func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) != 2 {
		return errors.New("addfeed: expects 2 arguments <feed name> <feed url>")
	}

	// Extract feed name and url
	feedName := cmd.arguments[0]
	feedUrl := cmd.arguments[1]

	// Create feed and connect to current user's ID
	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name: feedName,
		Url: feedUrl,
		UserID: user.ID,
	})
	if err != nil {
		return err
	}

	// Add entry to feed_follows database
	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return err
	}
	
	fmt.Println(feed)
	return nil
}

// Prints feed name, url, and user for all feeds stored in database.
func handlerFeeds(s *state, cmd command) error {
	if len(cmd.arguments) > 0 {
		return errors.New("feeds: expects zero arguments")
	}

	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	for idx, _ := range feeds {
		// Get name of user who created feed
		user, err := s.db.GetUserFromId(context.Background(), feeds[idx].UserID)
		if err != nil {
			return err
		}

		fmt.Println(feeds[idx].Name, feeds[idx].Url, user.Name)
	}

	return nil
}

// Current user follows feed at provided url.
func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) != 1 {
		return errors.New("follow: expects 1 argument <feed url>")
	}

	// Get current user's ID
	currentUserID := user.ID

	// Get id of feed at provided URL
	url := cmd.arguments[0]
	feed, err := s.db.GetFeedFromUrl(context.Background(), url)
	if err != nil {
		return err
	}
	feedID := feed.ID

	// Create a new feed follow record for current user
	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID: currentUserID,
		FeedID: feedID,
	})
	// Will return an error if user is already following that feed
	if err != nil {
		return err
	}

	fmt.Println(feed.Name, user.Name)

	return nil
}

// Prints all feeds followed by the current user.
func handlerFollowing(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) > 0 {
		return errors.New("following: expects zero arguments")
	}

	// Fetch feed follows for current user
	feedFollows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	for _, feed := range feedFollows {
		fmt.Println(feed.FeedName)
	}

	return nil
}

// Passes in current user as an argument to handler functions
func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(s *state, cmd command) error {
	return func(s *state, cmd command) error {
		// Get current user
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return err
		}

		// Call function with user
		err = handler(s, cmd, user)
		if err != nil {
			return err
		}

		return nil
	}
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.arguments) != 1 {
		return errors.New("unfollow: expects 1 argument <url>")
	}

	// Get feedID of provided URL
	feed, err := s.db.GetFeedFromUrl(context.Background(), cmd.arguments[0])
	if err != nil {
		return err
	}

	err = s.db.FeedUnfollow(context.Background(), database.FeedUnfollowParams{
		user.ID, 
		feed.ID,
	})
	if err != nil {
		return err
	}

	return nil
}

type browseFlags struct {
	Sort string
	Limit int
	SortOrder string
	Since time.Time // when zero, there is no filter
	SinceLabel string // value provided by user, for display
	Until time.Time // when zero, there is no filter
	UntilLabel string // value provided by user, for display
	AddedBy string // when "", there is no filter
	Page int
}

func parseBrowseFlags(args []string, now time.Time) (browseFlags, error){

	fs := flag.NewFlagSet("browse", flag.ContinueOnError)

	// Define default values of flags and -help text
	sort := fs.String("sort", "published", "options: published, title, feed")
	limit := fs.Int("limit", 5, "accepts integers")
	order := fs.String("order", "", "options: asc (default for title and feed), desc (default for published date)")
	addedBy := fs.String("added-by", "", "filters for posts added by provided user")
	page := fs.Int("page", 1, "page to start on")
	
	// variables used to parse --since flag
	var since time.Time
	var sinceLabel string
 
	fs.Func("since", "filters for posts newer than provided value (e.g. 5d, 24h, or YYYY-MM-DD)", func(s string) error {
		t, err := parseSinceValues(s, now)
		if err != nil {
			return err
		}
		since = t
		sinceLabel = s
		return nil
	})

	// variables used to parse --until flag
	var until time.Time
	var untilLabel string

	fs.Func("until", "filters for posts older than provided value (e.g. 5d, 24h, or YYYY-MM-DD)", func(s string) error {
		t, err := parseUntilValues(s, now)
		if err != nil {
			return err
		}
		until = t
		untilLabel = s
		return nil
	})

	if err := fs.Parse(args); err != nil {
		return browseFlags{}, err
	}


	// Reject stray positional arguments
	if fs.NArg() > 0 {
		return browseFlags{}, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}

	// Check for valid 'sort' value 
	switch *sort {
	case "published", "title", "feed":
	default:
		return browseFlags{}, fmt.Errorf("invalid --sort value %q (want 'published', 'title', or 'feed')", *sort)
	}

	// Set default 'order' flag value, if it is not provided by user
	if *order == "" {
		if *sort == "published" {
			*order = "desc"
		} else {
			*order = "asc"
		}
	}

	// Check for valid 'order' value
	switch *order {
	case "asc", "desc":
	default:
		return browseFlags{}, fmt.Errorf("invalid --order value %q (want 'asc' or 'desc')", *order)
	}

	// 'limit' must be a positive integer
	if *limit < 1 {
		return browseFlags{}, errors.New("--limit must equal at least 1")
	}

	// Add upper range for 'limit'
	if *limit > 1000 {
		return browseFlags{}, errors.New("--limit must be less than 1000")
	}

	// --since value must be before --until, if both flags are provided
	if !since.IsZero() && !until.IsZero() && !since.Before(until) {
		return browseFlags{}, errors.New("--since must be a time before --until")
	}

	// page must be at greater than 1
	if *page < 1 {
		return browseFlags{}, errors.New("--page must be at least 1")
	}

	return browseFlags{
		Sort: *sort,
		Limit: *limit,
		SortOrder: *order,
		Since: since,
		SinceLabel: sinceLabel,
		Until: until,
		UntilLabel: untilLabel,
		AddedBy: *addedBy,
		Page: *page,
	}, nil
}

// Helper function to format header of browse command output
func describeSort(sort, order string) string {
	direction := "ascending"
	if order == "desc" {
		direction = "descending"
	}

	var hint string
	switch {
	case sort == "published" && order == "desc":
		hint = "newest first"
	case sort == "published" && order == "asc":
		hint = "oldest first"
	case order == "asc":	// when sort=feed and sort=title
		hint = "A -> Z"
	default:	// when sort=feed and sort=title, order=desc
		hint = "Z -> A"
	}

	return fmt.Sprintf("%s (%s, %s)", sort, direction, hint)
}

func parseSinceValues(value string, now time.Time) (time.Time, error) {
	value = strings.TrimSpace(value)

	// Format 1: YYYY-MM-DD
	if t, err := time.ParseInLocation(time.DateOnly, value, time.Local); err == nil {
		if t.After(now) {
			return time.Time{}, fmt.Errorf("%s is in the future", value)
		}
		return t, nil
	}

	// Format 2: a number of days (e.g. 5d)
	if numString, ok := strings.CutSuffix(value, "d"); ok {
		days, err := strconv.Atoi(numString)
		if err != nil || days < 1 {
			return time.Time{}, fmt.Errorf("invalid number of days: %s", value)
		}

		return now.AddDate(0, 0, -days), nil
	}

	// Format 3: a Go duration (e.g. 24h, 90m, 1h30m)
	d, err := time.ParseDuration(value)
	if err != nil || d <= 0 {
		return time.Time{}, fmt.Errorf("invalid duration: %s", value)
	}
	return now.Add(-d), nil
}

func parseUntilValues(value string, now time.Time) (time.Time, error) {
	value = strings.TrimSpace(value)

	// Format 1: YYYY-MM-DD
	if t, err := time.ParseInLocation(time.DateOnly, value, time.Local); err == nil {
		if t.After(now) {
			return time.Time{}, fmt.Errorf("%s is in the future", value)
		}
		return t.AddDate(0, 0, 1), nil	// Move cutoff date to the start of the next day, so that --until is inclusive
	}

	// Format 2: a number of days (e.g. 5d)
	if numString, ok := strings.CutSuffix(value, "d"); ok {
		days, err := strconv.Atoi(numString)
		if err != nil || days < 1 {
			return time.Time{}, fmt.Errorf("invalid number of days: %s", value)
		}

		return now.AddDate(0, 0, -days), nil
	}

	// Format 3: a Go duration (e.g. 24h, 90m, 1h30m)
	d, err := time.ParseDuration(value)
	if err != nil || d <= 0 {
		return time.Time{}, fmt.Errorf("invalid duration: %s", value)
	}
	return now.Add(-d), nil
}

// Prints user's posts
func handlerBrowse(s *state, cmd command, user database.User) error {
	flags, err := parseBrowseFlags(cmd.arguments, time.Now())
	if errors.Is(err, flag.ErrHelp) {
		return nil // usage guidelines already printed
	}
	if err != nil {
		return err
	}

	// Get userID for AddedBy parameter
	var addedByUserID uuid.NullUUID
	if flags.AddedBy != "" {
		name := flags.AddedBy

		if name == "me" {
			addedByUserID = uuid.NullUUID{UUID: user.ID, Valid: true}
		} else {
			addedByUser, err := s.db.GetUser(context.Background(), name)
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("browse: no user named %q", flags.AddedBy)
			}
			if err != nil {
				return fmt.Errorf("couldn't look up user %q: %w", flags.AddedBy, err)
			}
			addedByUserID = uuid.NullUUID{UUID: addedByUser.ID, Valid: true}
		}
	}

	// Build database query parameters
	params := database.GetPostsForUserParams{
							UserID: user.ID,
							Sort: flags.Sort,
							SortOrder: flags.SortOrder,
							ResultLimit: int32(flags.Limit),
							AddedBy: addedByUserID,
	}
	if !flags.Since.IsZero() {
		params.Since = sql.NullTime{ Time: flags.Since.UTC(), Valid: true }
	}

	if !flags.Until.IsZero() {
		params.Until = sql.NullTime{ Time: flags.Until.UTC(), Valid: true}
	}

	// Describe since and until filters, if provided
	sinceStatus := ""
	if !flags.Since.IsZero() {
		sinceStatus = fmt.Sprintf(" • since: %s (%s)", flags.SinceLabel, flags.Since.Format("2006-01-02 15:04"))
	}
	untilStatus := ""
	if !flags.Until.IsZero() {
		untilStatus = fmt.Sprintf(" • until: %s (%s)", flags.UntilLabel, flags.Until.Format("2006-01-02 15:04"))
	}

	addedByStatus := ""
	if flags.AddedBy != "" {
		addedByStatus = fmt.Sprintf(" • added by: %s", flags.AddedBy)
	}

	interactive := term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))// Check that standard input and output are both connected to a terminal

	page := flags.Page
	// Run infinite loop
	for {
		params.ResultOffset = int32((page - 1) * flags.Limit)
		// Run query to fetch page
		posts, err := s.db.GetPostsForUser(context.Background(), params)
		if err != nil {
			return fmt.Errorf("couldn't get posts: %w", err)
		}

		if len(posts) == 0 {
			if page > 1 {
				fmt.Printf("Page %d is past the last page. Try a lower --page\n", page)
			} else if sinceStatus != "" {
				fmt.Printf("No posts found%s. Try an older --since value.\n", sinceStatus)
			} else if untilStatus != "" {
				fmt.Printf("No posts found%s. Try a newer --until value.\n", untilStatus)
			} else {
				fmt.Println("No posts yet. Follow some feeds and run `agg` command.")
			}
			return nil
		}

		total := int(posts[0].TotalCount)
		totalPages := (total + flags.Limit - 1) / flags.Limit
		

		// Display page
		if interactive {
			fmt.Print("\033[H\033[2J") // Clear screen
		}
		printPage(posts, flags, page, totalPages, total, interactive, sinceStatus, untilStatus, addedByStatus)

		// Finish if there's nothing to navigate
		if !interactive || totalPages == 1 {
			return nil
		}

		newPage, quit, err := waitForNavigation(page, totalPages)
		if err != nil {
			return err
		}
		if quit {
			fmt.Println() // Shell prompt will start on a fresh line
			return nil
		}
		page = newPage // Update to prev/next page
	}
}

// Keep reading keys until there is a valid move or quit
func waitForNavigation(page, totalPages int) (int, bool, error) {
	for {
		action, err := readNavKey()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return page, true, nil // input stream is closed, treat as quit
			}
			return page, true, err
		}

		switch action {
		case navNext:
			if page < totalPages {
				return page + 1, false, nil
			}
		case navPrev:
			if page > 1 {
				return page - 1, false, nil
			}
		case navQuit:
			return page, true, nil
		}
		// keep wating on unknown key, or on first and last page 
	}
}

func printPage(posts []database.GetPostsForUserRow, flags browseFlags, page, totalPages, total int, interactive bool, sinceStatus, untilStatus, addedByStatus string) {
	first := (page - 1) * flags.Limit + 1
	last := first + len(posts) - 1
	fmt.Printf("Showing posts %d-%d of %d (page %d of %d), sorted by %s%s%s%s\n\n", 
	first, last, total, page, totalPages, describeSort(flags.Sort, flags.SortOrder), sinceStatus, untilStatus, addedByStatus)

	for _, post := range posts {
		fmt.Printf("* %s\n", post.Title)
		fmt.Printf("	%s\n", post.PublishedAt.Format(time.DateOnly))
		fmt.Printf("	%s\n\n", post.Url)
	}

	// No
	if !interactive {
		if page < totalPages {
			fmt.Printf("Page %d of %d • user --page=%d for more\n", page, totalPages, page + 1)
		} 
		return
	}

	// Print the navigation options possible from the current page
	var keys []string
	if page > 1 {
		keys = append(keys, "[<] prev")
	}
	if page < totalPages {
		keys = append(keys, "[>] next")
	}
	keys = append(keys, "[q] quit")
	fmt.Printf("	%s\n", strings.Join(keys, "	"))
}