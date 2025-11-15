# Gator — Blog Aggregator CLI

Gator is a small CLI for collecting and browsing RSS posts stored in Postgres.

Requirements
- Postgres (server and a database).
- Go (see module's go version in [go.mod](go.mod)).

Install
- From anywhere (downloads the module binary to $GOBIN or $GOPATH/bin):
  ```sh
  go install example.com/gator@latest
  ```
- Or build/run locally:
  ```sh
  go build ./...
  ./gator <command> [args...]
  # or
  go run . <command> [args...]
  ```

Config
- Gator reads its config from a file named `.gatorconfig.json` in your home directory (see [`config.Config`](internal/config/config.go)).
- Example file (~/.gatorconfig.json):
  ```json
  {
    "db_url": "postgres://user:password@localhost:5432/gator_db?sslmode=disable",
    "current_user_name": ""
  }
  ```
- You can set the current user via the CLI (see commands below) or edit this file manually.

Database
- Run migrations / create tables in your Postgres database (the SQL schema is in `sql/schema`).
- Ensure `db_url` in the config points to your Postgres instance.

Common commands
- Register a new user:
  ```sh
  gator register <name>
  ```
  (See [`handlerRegister`](command_register.go))
- Set current user:
  ```sh
  gator login <name>
  ```
  (See [`handlerLogin`](command_login.go))
- Add a feed (must be logged in):
  ```sh
  gator addfeed "<name>" "<feed_url>"
  ```
  (See [`handlerAddFeed`](command_add_feed.go))
- Follow a feed (must be logged in):
  ```sh
  gator follow <feed_url>
  ```
  (See [`handlerFollow`](command_follow.go))
- Unfollow a feed (must be logged in):
  ```sh
  gator unfollow <feed_url>
  ```
  (See [`handlerUnfollow`](command_follow.go))
- List feeds:
  ```sh
  gator feeds
  ```
  (See [`handlerFeeds`](command_feeds.go))
- Browse aggregated posts (must be logged in):
  ```sh
  gator browse [limit]
  ```
  (See [`handlerBrowse`](command_browse.go))
- Start a single aggregation pass (collect one feed):
  ```sh
  gator agg 1s
  ```
  (See [`handlerAgg`](command_agg.go))
- List users / reset DB:
  ```sh
  gator users
  gator reset
  ```

Notes
- The config read/write logic is implemented in [`internal/config/config.go`](internal/config/config.go).
- The CLI entry point is [`main.go`](main.go).
- DB access code is in [`internal/database`](internal/database).

Files / symbols referenced
- [`main.go`](main.go)
- [`internal/config/config.go`](internal/config/config.go) — [`config.Config`](internal/config/config.go)
- [`command_register.go`](command_register.go) — [`handlerRegister`](command_register.go)
- [`command_login.go`](command_login.go) — [`handlerLogin`](command_login.go)
- [`command_add_feed.go`](command_add_feed.go) — [`handlerAddFeed`](command_add_feed.go)
- [`command_follow.go`](command_follow.go) — [`handlerFollow`](command_follow.go), [`handlerUnfollow`](command_follow.go), [`handlerFollowing`](command_follow.go)
- [`command_browse.go`](command_browse.go) — [`handlerBrowse`](command_browse.go)
- [`command_agg.go`](command_agg.go) — [`handlerAgg`](command_agg.go)
- [`go.mod`](go.mod)
- SQL schema and queries: [`sql/schema`](sql/schema), [`sql/queries`](sql/queries)
