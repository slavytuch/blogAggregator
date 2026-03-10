# Blog aggregator

## Requirements:

* Postgresql
* Go 1.25^

## Installation steps:
1. Create gator config at ~/.gatorconfig.json with default values `{"db_url":"postgres://postgres:postgres@localhost:5432/gator?sslmode=disable","current_user_name":""}`, change username, password, database and ssl according to your database credentials
2. Execute `go install github.com/slavytuch/blogAggregator`

## Usage:

General signature - `blogAggregator <command>`

### List of commands:

* `login <username>` - act as `<username>`
* `register <username>` - add user to db and login
* `reset` - drops all records
* `agg <interval>` - scrapes added feed posts every <interval>
* `addfeed <name> <url>` - adds feed, adds it to your follow
* `feeds` - lists all feeds
* `follow <url>` - adds feed with `<url>` to your following
* `unfollow <url>` - removes feed from your following
* `following` - lists all feeds that you follow
* `browse <limit>` - display `<limit>`(optional, default = 2) most recent posts from followed feeds

