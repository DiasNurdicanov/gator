package main

import (
	"fmt"
)

type command struct {
	Name string
	Args []string
}

type commandsList map[string]func(*state, command) error

type commands struct {
	list commandsList
}

func (c *commands) run(s *state, cmd command) error {
	f, ok := c.list[cmd.Name]

	if !ok {
		return fmt.Errorf("there is no registerd command with name: %s", cmd.Name)
	}

	return f(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.list[name] = f
}
