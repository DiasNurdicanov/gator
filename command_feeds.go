package main

import (
	"context"
	"fmt"
)

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetAllFeeds(context.Background())

	if err != nil {
		return fmt.Errorf("couldn't get feeds: %w", err)
	}

	if len(feeds) == 0 {
		fmt.Println("No feeds found.")
		return nil
	}

	fmt.Printf("Found %d feeds:\n", len(feeds))
	for _, feed := range feeds {
		fmt.Println()
		fmt.Printf(" * Name:          %s\n", feed.Name)
		fmt.Printf(" * URL:           %s\n", feed.Url)
		fmt.Printf(" * User:          %v\n", feed.Username)
		fmt.Println()
		fmt.Println("=====================================")
	}

	return nil
}
