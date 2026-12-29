# Gator

Gator is a command-line RSS feed aggregator written in Go. It allows users to register, follow RSS feeds, fetch posts, and browse aggregated content from the terminal.

## Prerequisites

Before running Gator, you'll need:

- **Go** installed (version required by `go.mod`).
- **PostgreSQL** installed and running.
- **Git** to clone and track the repository.

## Installation

Install Gator using `go install`:

```bash
go install <your-module-path>@latest
```

Make sure your Go binary directory is included in your system's `PATH`.

Alternatively, clone the repository and build it locally:

```bash
git clone <your-repository-url>
cd gator
go build -o gator .
```

## Configuration

Gator uses a configuration file located at:

```text
~/.gatorconfig.json
```

Create the file and add your PostgreSQL connection string:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

Replace the username, password, and database name with your PostgreSQL credentials.

## Database setup

Create a PostgreSQL database for Gator:

```sql
CREATE DATABASE gator;
```

Run the database migrations using Goose from the repository root:

```bash
goose -dir sql/schema postgres "postgres://username:password@localhost:5432/gator?sslmode=disable" up
```

Replace the connection string with your own database credentials.

## Running Gator

Once PostgreSQL is running, the configuration file is populated, and the migrations have been applied, you can run Gator:

```bash
gator
```

If you built it locally instead:

```bash
./gator
```

## Available commands

Here are some of the commands you can use:

| Command                | Description                                  |
| ---------------------- | -------------------------------------------- |
| `register <username>`  | Register a new user.                         |
| `login <username>`     | Log in as an existing user.                  |
| `reset`                | Reset the users in the database.             |
| `users`                | List registered users.                       |
| `addfeed <name> <url>` | Add a new RSS feed.                          |
| `feeds`                | List available feeds.                        |
| `follow <url>`         | Follow an RSS feed.                          |
| `unfollow <url>`       | Unfollow an RSS feed.                        |
| `following`            | List the feeds followed by the current user. |
| `agg <duration>`       | Start periodically fetching RSS feeds.       |
| `browse [limit]`       | Browse posts from followed feeds.            |

### Example workflow

Register a user:

```bash
gator register jay
```

Add an RSS feed:

```bash
gator addfeed "Hacker News" "https://news.ycombinator.com/rss"
```

Follow a feed:

```bash
gator follow https://news.ycombinator.com/rss
```

Start aggregating feeds:

```bash
gator agg 1m
```

Browse the latest posts:

```bash
gator browse 5
```

The `agg` command runs continuously, fetching feeds at the specified interval. Keep it running in a terminal while using another terminal to browse posts.

