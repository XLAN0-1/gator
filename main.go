package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"gator/internal/config"
	"gator/internal/database"
	"os"
	"time"

	"strconv"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

type State struct {
	db     *database.Queries
	Config *config.Config
}

type command struct {
	Name      string
	Arguments []string
}

type commands struct {
	commands map[string]func(*State, command) error
}

func (c *commands) run(s *State, cmd command) error {
	function := c.commands[cmd.Name]

	if err := function(s, cmd); err != nil {
		return err
	}
	return nil
}

func (c *commands) register(name string, f func(s *State, cmd command) error) {
	c.commands[name] = f
}

func handlerLogin(s *State, cmd command) error {
	if len(cmd.Arguments) == 0 {
		fmt.Println("username required")
		return errors.New("arguments can not be empty")
	}

	s.Config.CurrentUserName = cmd.Arguments[0]

	username := cmd.Arguments[0]
	userExists, _ := s.db.GetUser(context.Background(), username)

	if userExists.ID == uuid.Nil {
		fmt.Println("user doesn't exists")
		return errors.New("bad command")
	}

	if err := config.SetUser(*s.Config); err != nil {
		fmt.Println(err)
		return errors.New("error setting config file")
	}

	fmt.Printf("username successfully set to %s", s.Config.CurrentUserName)
	return nil
}

func handlerRegister(s *State, cmd command) error {
	if len(cmd.Arguments) == 0 {
		fmt.Println("no name provided")
		return errors.New("arguments can not be empty")
	}

	username := cmd.Arguments[0]
	s.Config.CurrentUserName = cmd.Arguments[0]
	userExists, _ := s.db.GetUser(context.Background(), username)

	if userExists.ID != uuid.Nil {
		fmt.Println("user already exists")
		return errors.New("bad command")
	}

	createUserParams := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      username,
	}

	_, err := s.db.CreateUser(context.Background(), createUserParams)
	if err != nil {
		fmt.Println("error creating a new user")
		return errors.New("internal server")
	}

	if err := config.SetUser(*s.Config); err != nil {
		fmt.Println(err)
		return errors.New("error setting config file")
	}

	fmt.Println("user was created")

	return nil
}

func handlerReset(s *State, cmd command) error {
	if err := s.db.ClearData(context.Background()); err != nil {
		fmt.Println("error clearing users table")
		return errors.New("interal server error")
	}

	fmt.Println("users table cleared successfully")
	return nil
}

func handlerUsers(s *State, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	loggedInUser := s.Config.CurrentUserName

	if err != nil {
		fmt.Println("errors getting all users")
		return errors.New("internal server")
	}

	for _, user := range users {
		if user == loggedInUser {
			fmt.Printf("* %s (current)\n", user)
		} else {
			fmt.Printf("* %s\n", user)
		}
	}

	return nil
}

func handlerAddFeed(s *State, cmd command, user database.User) error {
	if len(cmd.Arguments) != 2 {
		fmt.Println("add feed requires 2 argument")
		return errors.New("invalid number of arguments")
	}

	feedName := cmd.Arguments[0]
	feedUrl := cmd.Arguments[1]

	createFeedParams := database.CreateFeedParams{
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		Name:      feedName,
		Url:       feedUrl,
	}

	feed, err := s.db.CreateFeed(context.Background(), createFeedParams)
	if err != nil {
		fmt.Println(err)
		fmt.Println("error creating feed")
	}
	fmt.Println(feed)

	createFeedFollowParams := database.CreateFeedFollowParams{
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	feedFollow, err := s.db.CreateFeedFollow(context.Background(), createFeedFollowParams)
	if err != nil {
		return err
	}

	fmt.Println(feedFollow)
	return nil
}

func handlerAgg(s *State, cmd command) error {
	timeBetweenRequests, err := time.ParseDuration(cmd.Arguments[0])
	if err != nil {
		return err
	}

	fmt.Printf("Collecting requests every %v\n", timeBetweenRequests)
	ticker := time.NewTicker(timeBetweenRequests)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func handlerFeeds(s *State, cmd command) error {
	fmt.Println("feedName - feedUrl - username")
	feeds, err := s.db.GetFeedsSummary(context.Background())

	if err != nil {
		fmt.Println("error fetching all feeds")
		return err
	}

	for _, feed := range feeds {
		fmt.Printf("%s - %s - %s\n", feed.Feedname, feed.Url, feed.Username)
	}
	return nil
}

func handlerFollowFeed(s *State, cmd command, user database.User) error {
	if len(cmd.Arguments) != 1 {
		fmt.Println("follow feed requires exactly one argument")
		return errors.New("invalid arguments")
	}

	feed, err := s.db.GetFeedByUrl(context.Background(), cmd.Arguments[0])
	if err != nil {
		// feed most likely not found
		return err
	}

	createFeedFollowsParams := database.CreateFeedFollowParams{
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	feedFollow, err := s.db.CreateFeedFollow(context.Background(), createFeedFollowsParams)

	if err != nil {
		fmt.Println("error creating feed follow")
		return err
	}

	fmt.Print(feedFollow)
	return nil
}

func handlerFollowing(s *State, cmd command, user database.User) error {
	feedsFollows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	for _, feedFollow := range feedsFollows {
		fmt.Println(feedFollow.Feedname)
	}

	return nil
}

func handlerBrowse(s *State, cmd command, user database.User) error {
	defaultLimit := 2
	if len(cmd.Arguments) == 1 {
		num, err := strconv.Atoi(cmd.Arguments[0])
		if err != nil {
			fmt.Println(err)
			return err
		}
		defaultLimit = num
	}

	getPostsParams := database.GetPostForUserParams{
		ID:    user.ID,
		Limit: int32(defaultLimit),
	}

	feeds, err := s.db.GetPostForUser(context.Background(), getPostsParams)
	if err != nil {
		fmt.Println(err)
		return err
	}

	fmt.Println("ya")
	for _, feed := range feeds {
		fmt.Println(feed.Title)
		fmt.Println(feed.Description)
		fmt.Println("--------")
	}

	return nil
}

func handlerUnfollow(s *State, cmd command, user database.User) error {
	if len(cmd.Arguments) != 1 {
		fmt.Println("unfollows takes just 1 argument")
		return errors.New("invalid arguments")
	}

	feed, err := s.db.GetFeedByUrl(context.Background(), cmd.Arguments[0])

	if err != nil {
		return err
	}

	if feed.ID == 0 {
		return errors.New("feed not found")
	}

	deleteFeedFollowParams := database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	fmt.Println(deleteFeedFollowParams)
	s.db.DeleteFeedFollow(context.Background(), deleteFeedFollowParams)
	return nil
}

func scrapeFeeds(s *State) {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return
	}
	if feed.Url == "" {
		return
	}

	// mark feed as fetched
	s.db.MarkFeedFetched(context.Background(), feed.ID)
	feedFetched, err := FetchFeed(context.Background(), feed.Url)
	if err != nil {
		return
	}

	for _, f := range feedFetched.Channel.Item {
		formattedTime, err := time.Parse(time.RFC1123Z, f.PubDate)
		var nullTime sql.NullTime = sql.NullTime{
			Valid: false,
		}
		if err != nil {
			fmt.Println(err)
			return
		}
		nullTime = sql.NullTime{
			Time:  formattedTime,
			Valid: true,
		}

		fmt.Println(formattedTime)
		createPostParams := database.CreatePostParams{
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Description: f.Description,
			Title:       f.Title,
			Url:         f.Link,
			PublishedAt: nullTime,
			FeedID: sql.NullInt32{
				Int32: feed.ID,
				Valid: true,
			},
		}
		post, err := s.db.CreatePost(context.Background(), createPostParams)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(post)
	}
}

func middlewareLoggedIn(handler func(s *State, cmd command, user database.User) error) func(*State, command) error {
	return func(s *State, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.Config.CurrentUserName)
		if err != nil {
			return err
		}

		return handler(s, cmd, user)
	}
}

func main() {
	configFile, err := config.Read()
	if err != nil {
		fmt.Println(err)
	}

	db, err := sql.Open("postgres", configFile.DbUrl)
	if err != nil {
		os.Exit(1)
	}

	dbQueries := database.New(db)

	globalState := State{
		db:     dbQueries,
		Config: &configFile,
	}

	commands := commands{
		commands: make(map[string]func(*State, command) error),
	}

	// register handlers
	commands.register("login", handlerLogin)
	commands.register("register", handlerRegister)
	commands.register("reset", handlerReset)
	commands.register("users", handlerUsers)
	commands.register("agg", handlerAgg)
	commands.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	commands.register("feeds", handlerFeeds)
	commands.register("follow", middlewareLoggedIn(handlerFollowFeed))
	commands.register("following", middlewareLoggedIn(handlerFollowing))
	commands.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	commands.register("browse", middlewareLoggedIn(handlerBrowse))

	args := os.Args
	if len(args) < 2 {
		fmt.Println("not enough arguments provided")
		os.Exit(1)
	}

	commandName := args[1]
	commandArguments := args[2:]

	_, exists := commands.commands[commandName]
	if !exists {
		fmt.Println("command does not exist")
		os.Exit(1)
	}

	command := command{
		Name:      commandName,
		Arguments: commandArguments,
	}

	if err := commands.run(&globalState, command); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

}
