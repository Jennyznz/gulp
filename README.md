# Gulp
Gulp is a command-line RSS feed aggregator written in Go. It allows you to register users and RSS feeds, as well as follow feeds added by other users. Posts from aggregated feeds are collected into a PostgreSQL database so that you can browse them right in your terminal.

## Features
- Continually running aggregator that scrapes feeds and saves posts
- Multi-user support
- Add RSS feeds
- Follow and unfollow feeds added by other users
- Browse posts from followed feeds

## Commands
Usage: `go run . <command> [args...]`

| Command | Description |
|---|---|
| `register <username>` | Creates a new user and logs into the account. Username must not exist yet. |
| `login <username>` | Logs in if provided username is exists. |
| `users` | Lists all users. |
| `reset` | Deletes all existing users (and their feed and follows). Intended for development. |
| `addfeed <name> <url>` | Creates a feed. You automatically follow feeds you add. |
| `feeds` | Lists all feeds with their name, URL, and the user who added them |
| `follow <url>` | Follows an existing feed. |
| `unfollow <url>` | Unfollows a feed. |
| `following` | Lists the feeds you follow. |
| `agg <interval>` | Aggregate feeds at provided interval (e.g. 30s, 5m, 1h30m; units: ns, us, ms, s, m, h). Prints resulting feeds. |
| `browse [flags]` | Shows the latest posts from feeds you follow. See [browse flags](#browse). |

### Flags

#### `browse`
Usage:  `go run . browse --<flag>=<value>`
| Flag | Values | Default | Description |
|---|---|---|---|
| `sort` | `published`, `title`, `feed` | `published` | Sort posts by either published date, or alphabetically by post title or feed name |
| `limit` | positive integers (e.g. 10) | `5` | Adjust number of posts returned by output |
| `order` | `asc`, `desc` | `asc` (when sort value is `published`), `desc` (when sort value is `title` or `feed`) | Adjust order of posts returned by output |
| `added-by` | any existing user's username | none | Filter posts by those from feeds added by specified user |
| `since` | Accepts a number of days (e.g. 10d), a duration accepted by Go's time.ParseDuration function (e.g. 1h30m), or a date in YYYY-MM-DD format | none | Filter posts by those from with published-at dates after specified time |
| `until` | Accepts a number of days (e.g. 10d), a duration accepted by Go's time.ParseDuration function (e.g. 1h30m), or a date in YYYY-MM-DD format | none | Filter posts by those from with published-at dates before specified time, inclusive |


## Prerequisites
- Go (1.22 or later)
- PostgreSQL (15 or later)

## Setup
1. Install Go and PostgreSQL
2. Start Postgres server

MacOS (Homebrew; replace 16 with your version): 
```
brew services start postgresql@16
```
Linux/WSL: 
```
sudo service postgresql start
```
Linux with systemd: 
```
sudo systemctl start postgresql
```
3. Connect to Postgres server
    - MacOS: 
        ```
        psql postgres
        ```
    - Linux/WSL: 
        ```
        sudo -u postgres psql
        ```
        Then set a password for the `postgres` user:
        ``` 
        ALTER USER postgres PASSWORD 'postgres';
        ```

4. In the psql session, create the database, then exit with `\q`:
    ```sql
    CREATE DATABASE gulp;
    ```
5. Clone the repo and install Gulp and goose:
    ```bash
    git clone https://github.com/<your-username>/gulp.git
    cd gulp
    go install .
    go install github.com/pressly/goose/v3/cmd/goose@latest
    ```
    Make sure `$(go env GOPATH)/bin` is on your PATH.
6. Run the migrations:
    ```bash
    cd sql/schema
    goose postgres "postgres://postgres:postgres@localhost:5432/gulp?sslmode=disable" up
    ```
    On macOS, use `postgres://<your-mac-username>@localhost:5432/gulp?sslmode=disable`.
7. Create config file at ~/.gulpconfig.json
    ```
    {
        "db_url": "postgres://postgres:postgres@localhost:5432/gulp?sslmode=disable"
    }
    ```
    On MacOS, use `postgres://<you-mac-username>:@localhost:5432/gulp?sslmode=disable`

## License
MIT