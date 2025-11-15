package main

import (
	"context"
	"fmt"
)

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetAllUsers(context.Background())

	if err != nil {
		return fmt.Errorf("couldn't get users: %w", err)
	}

	for _, user := range users {
		text := fmt.Sprintf("* %s", user.Name)

		if s.config.CurrentUserName == user.Name {
			text += " (current)"
		}

		fmt.Println(text)
	}

	return nil
}
