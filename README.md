# Gator

Gator is a small RSS feed aggregator CLI. It stores users, feeds, follows, and
posts in Postgres, then lets you collect and browse feed items from your
terminal.

## Prerequisites

You need these installed before running Gator:

- Go
- Postgres

Go is only needed to build or install the CLI. Go programs compile to native
binaries, so after `go build` or `go install` you can run the installed command
without the Go toolchain. Use `go run .` for development only.

## Database Setup

Create a Postgres database:

```sh
createdb gator
```

Run the migrations in `sql/schema`. They are written for
[`goose`](https://github.com/pressly/goose):

```sh
go install github.com/pressly/goose/v3/cmd/goose@latest
goose -dir sql/schema postgres "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable" up
```

Adjust the connection string for your local Postgres user, password, host, and
database name.

## Config

Gator reads its config from `~/.gatorconfig.json`.

Create that file:

```json
{
    "db_url": "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable",
    "current_user_name": ""
}
```

`db_url` must point at the Postgres database you migrated. Gator updates
`current_user_name` when you run `register` or `login`.

## Install

Install the CLI with `go install`:

```sh
go install github.com/tsuyoshi64/tsu-aggregator@latest
```

Because this repository's module path ends in `tsu-aggregator`, Go installs the
binary with that name. If this project is published under a module path ending
in `gator`, the installed production command will be `gator`.

For local development from a clone:

```sh
go install .
```

Make sure your Go binary directory is on your `PATH`:

```sh
export PATH="$PATH:$(go env GOPATH)/bin"
```

## Usage

The examples below use the intended production command name, `gator`. If you
installed this repo as-is, replace `gator` with `tsu-aggregator`.

Register and log in:

```sh
gator register alice
gator login alice
```

Add a feed. The user who adds a feed follows it automatically:

```sh
gator addfeed "Boot.dev Blog" "https://blog.boot.dev/index.xml"
```

List feeds and follows:

```sh
gator feeds
gator following
```

Follow or unfollow an existing feed:

```sh
gator follow "https://blog.boot.dev/index.xml"
gator unfollow "https://blog.boot.dev/index.xml"
```

Collect posts from feeds every minute:

```sh
gator agg 1m
```

Browse posts from feeds followed by the current user:

```sh
gator browse
gator browse 10
```

Other commands:

```sh
gator users
gator reset
```

`reset` clears the users table and cascades through user-owned data, so use it
only when you want a blank local database.
