# go-learning

Practice projects from learning Go for backend development.
Built while following the Udemy course *Go (Golang) Backend Masterclass: REST APIs & Microservices*.

## 16-Linkboard

A small link-sharing site: users register, submit links, vote and comment.
Built with `net/http`, `html/template`, SQLite (`modernc.org/sqlite`), bcrypt and cookie sessions.

### Setup

Run every command from the **repo root**: the app finds `users_database.db` and its templates
relative to the folder you start it in.

The database file is gitignored, so a fresh clone needs one created:

1. Create the tables (needs the `sqlite3` CLI, preinstalled on macOS):

   ```bash
   sqlite3 users_database.db < 16-Linkboard/script/table.sql
   ```

2. Fill it with test data (15 users, 120 posts, votes and comments):

   ```bash
   go run ./16-Linkboard/cmd/seed
   ```

3. Start the server and open http://localhost:8080:

   ```bash
   go run ./16-Linkboard
   ```

To log in as a seed user, use an email like `alice@seed.test` with the password in the
`SeedPassword` constant in `16-Linkboard/cmd/seed/main.go`.

To start over with fresh test data, run `go run ./16-Linkboard/cmd/seed -reset`. It only replaces
the `@seed.test` users and their posts, votes and comments; anything you added yourself stays.
