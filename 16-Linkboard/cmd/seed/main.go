// Command seed fills users_database.db with fake users, posts, votes and
// comments so the 16-Linkboard site has enough data to test pagination, sorting,
// search and the comments page.
//
// Run from the repo root:
//
//	go run ./16-Linkboard/cmd/seed          // add seed data (refuses if it already exists)
//	go run ./16-Linkboard/cmd/seed -reset   // remove previous seed data, then add it again
//
// Every seed user has an email ending in @seed.test, and -reset only deletes
// rows owned by those users, so real users and posts are never touched.
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

const (
	seedEmailDomain = "@seed.test"

	// SeedPassword is the login password shared by every seed user.
	// It is only for local testing; never reuse it anywhere real.
	SeedPassword = "seed-pass-123"

	numPosts      = 120
	maxComments   = 7
	postAgeDays   = 60
	randomSeed    = 16                    // fixed so every run produces the same data
	sqliteTimeFmt = "2006-01-02 15:04:05" // same format as CURRENT_TIMESTAMP
)

var seedNames = []string{
	"Alice", "Ben", "Chloe", "Daniel", "Emma", "Felix", "Grace", "Henry",
	"Iris", "Jonas", "Kira", "Liam", "Mia", "Noah", "Olivia",
}

var (
	titleTemplates = []string{
		"Show HN: %s",
		"Why %s matters more than you think",
		"A beginner's guide to %s",
		"Lessons learned from a year of %s",
		"How we scaled %s to a million requests",
		"%s in 100 lines of code",
		"The hidden costs of %s",
		"Ask HN: How do you approach %s?",
		"Understanding %s from first principles",
		"%s: a practical deep dive",
		"Stop doing %s wrong",
		"What I wish I knew about %s",
	}
	topics = []string{
		"Go generics", "goroutines and channels", "SQLite in production",
		"HTTP middleware", "database migrations", "table-driven tests",
		"context cancellation", "REST API design", "session cookies",
		"bcrypt password hashing", "HTML templates", "connection pooling",
		"structured logging", "graceful shutdown", "rate limiting",
		"SQL indexes", "error wrapping in Go", "dependency injection",
		"Docker for Go apps", "pagination with OFFSET", "CSRF protection",
		"WebSockets", "the repository pattern", "profiling with pprof",
	}
	urlHosts = []string{"https://example.com", "https://example.org", "https://example.net"}

	commentBodies = []string{
		"Great write-up, thanks for sharing!",
		"I ran into the same problem last month. This would have saved me hours.",
		"Interesting, but I'm not sure this holds up under heavy load.",
		"Does anyone have benchmarks comparing this to the standard library approach?",
		"We tried this at work and ended up rolling it back. YMMV.",
		"Bookmarked. The section on error handling is especially good.",
		"Nice. Would love a follow-up on testing this.",
		"I think the title oversells it a bit, but the content is solid.",
		"This is exactly what I needed for my side project.",
		"Can you share the full source code?",
		"The trade-offs section is the most honest I've seen on this topic.",
		"Minor nit: the second example leaks a goroutine.",
		"Simple and clear. More posts like this please.",
		"How does this compare with what Rails or Django do?",
		"I disagree with the conclusion, but upvoted for the discussion.",
	}
)

func main() {
	dbPath := flag.String("db", "users_database.db", "path to the SQLite database")
	reset := flag.Bool("reset", false, "delete existing seed data before seeding")
	flag.Parse()

	db, err := sql.Open("sqlite", *dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	if err := run(context.Background(), db, *reset); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, db *sql.DB, reset bool) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var existing int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM users WHERE email LIKE ?`, "%"+seedEmailDomain).Scan(&existing); err != nil {
		return err
	}
	if existing > 0 {
		if !reset {
			return fmt.Errorf("found %d seed users already; run with -reset to replace them", existing)
		}
		if err := deleteSeedData(ctx, tx); err != nil {
			return fmt.Errorf("reset: %w", err)
		}
		fmt.Printf("Removed previous seed data (%d users)\n", existing)
	}

	rng := rand.New(rand.NewSource(randomSeed))
	now := time.Now().UTC()

	userIDs, err := insertUsers(ctx, tx, now)
	if err != nil {
		return fmt.Errorf("users: %w", err)
	}

	posts, err := insertPosts(ctx, tx, rng, userIDs, now)
	if err != nil {
		return fmt.Errorf("posts: %w", err)
	}

	// Include the real posts that already exist so they get some activity too.
	existingPosts, err := loadNonSeedPosts(ctx, tx)
	if err != nil {
		return fmt.Errorf("load existing posts: %w", err)
	}
	allPosts := append(existingPosts, posts...)

	votes, err := insertVotes(ctx, tx, rng, userIDs, allPosts, now)
	if err != nil {
		return fmt.Errorf("votes: %w", err)
	}

	comments, err := insertComments(ctx, tx, rng, userIDs, allPosts, now)
	if err != nil {
		return fmt.Errorf("comments: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	fmt.Printf("Seeded %d users, %d posts, %d votes, %d comments\n",
		len(userIDs), len(posts), votes, comments)
	fmt.Printf("Log in as e.g. %s%s with the password in SeedPassword (16-Linkboard/cmd/seed/main.go)\n",
		strings.ToLower(seedNames[0]), seedEmailDomain)
	return nil
}

type seededPost struct {
	id        int64
	createdAt time.Time
}

// deleteSeedData removes everything owned by seed users. Deletes are explicit
// because ON DELETE CASCADE only works when PRAGMA foreign_keys is on.
func deleteSeedData(ctx context.Context, tx *sql.Tx) error {
	const seedUsers = `SELECT id FROM users WHERE email LIKE ?`
	const seedPosts = `SELECT id FROM posts WHERE user_id IN (` + seedUsers + `)`
	pattern := "%" + seedEmailDomain

	statements := []struct {
		query string
		args  int // how many times the pattern is used
	}{
		{`DELETE FROM votes WHERE user_id IN (` + seedUsers + `) OR post_id IN (` + seedPosts + `)`, 2},
		{`DELETE FROM comments WHERE user_id IN (` + seedUsers + `) OR post_id IN (` + seedPosts + `)`, 2},
		{`DELETE FROM posts WHERE user_id IN (` + seedUsers + `)`, 1},
		{`DELETE FROM user_events WHERE user_id IN (` + seedUsers + `)`, 1},
		{`DELETE FROM users WHERE email LIKE ?`, 1},
	}
	for _, s := range statements {
		args := make([]any, s.args)
		for i := range args {
			args[i] = pattern
		}
		if _, err := tx.ExecContext(ctx, s.query, args...); err != nil {
			return err
		}
	}
	return nil
}

func insertUsers(ctx context.Context, tx *sql.Tx, now time.Time) ([]int64, error) {
	// Hash once and reuse: bcrypt is deliberately slow.
	hash, err := bcrypt.GenerateFromPassword([]byte(SeedPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Register users before the oldest post so timestamps make sense.
	registeredAt := now.AddDate(0, 0, -postAgeDays-1).Format(sqliteTimeFmt)

	ids := make([]int64, 0, len(seedNames))
	for _, name := range seedNames {
		email := strings.ToLower(name) + seedEmailDomain
		res, err := tx.ExecContext(ctx,
			`INSERT INTO users (name, email, hashed_password, created_at) VALUES (?, ?, ?, ?)`,
			name, email, string(hash), registeredAt)
		if err != nil {
			return nil, err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO user_events (user_id, event_type, created_at) VALUES (?, ?, ?)`,
			id, "registered", registeredAt); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func insertPosts(ctx context.Context, tx *sql.Tx, rng *rand.Rand, userIDs []int64, now time.Time) ([]seededPost, error) {
	posts := make([]seededPost, 0, numPosts)
	for i := 0; i < numPosts; i++ {
		topic := topics[rng.Intn(len(topics))]
		title := fmt.Sprintf(titleTemplates[rng.Intn(len(titleTemplates))], topic)
		url := fmt.Sprintf("%s/posts/%s-%d", urlHosts[rng.Intn(len(urlHosts))], slugify(topic), i+1)
		createdAt := now.Add(-time.Duration(rng.Int63n(int64(postAgeDays * 24 * time.Hour))))

		res, err := tx.ExecContext(ctx,
			`INSERT INTO posts (title, url, user_id, created_at) VALUES (?, ?, ?, ?)`,
			title, url, userIDs[rng.Intn(len(userIDs))], createdAt.Format(sqliteTimeFmt))
		if err != nil {
			return nil, err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return nil, err
		}
		posts = append(posts, seededPost{id: id, createdAt: createdAt})
	}
	return posts, nil
}

func loadNonSeedPosts(ctx context.Context, tx *sql.Tx) ([]seededPost, error) {
	rows, err := tx.QueryContext(ctx, `
SELECT p.id, p.created_at FROM posts p
JOIN users u ON u.id = p.user_id
WHERE u.email NOT LIKE ?`, "%"+seedEmailDomain)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []seededPost
	for rows.Next() {
		var p seededPost
		var raw string
		if err := rows.Scan(&p.id, &raw); err != nil {
			return nil, err
		}
		p.createdAt, err = parseSQLiteTime(raw)
		if err != nil {
			return nil, fmt.Errorf("post %d: %w", p.id, err)
		}
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

// insertVotes gives each post a skewed number of votes: most get a few,
// some get many, so "popular" ordering is clearly visible.
func insertVotes(ctx context.Context, tx *sql.Tx, rng *rand.Rand, userIDs []int64, posts []seededPost, now time.Time) (int, error) {
	total := 0
	for _, p := range posts {
		n := int(math.Round(math.Pow(rng.Float64(), 2) * float64(len(userIDs))))
		for _, idx := range rng.Perm(len(userIDs))[:n] { // Perm keeps (user, post) unique
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO votes (user_id, post_id, created_at) VALUES (?, ?, ?)`,
				userIDs[idx], p.id, randomTimeAfter(rng, p.createdAt, now).Format(sqliteTimeFmt)); err != nil {
				return 0, err
			}
			total++
		}
	}
	return total, nil
}

func insertComments(ctx context.Context, tx *sql.Tx, rng *rand.Rand, userIDs []int64, posts []seededPost, now time.Time) (int, error) {
	total := 0
	for _, p := range posts {
		n := rng.Intn(maxComments + 1)
		for j := 0; j < n; j++ {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO comments (body, user_id, post_id, created_at) VALUES (?, ?, ?, ?)`,
				commentBodies[rng.Intn(len(commentBodies))],
				userIDs[rng.Intn(len(userIDs))],
				p.id,
				randomTimeAfter(rng, p.createdAt, now).Format(sqliteTimeFmt)); err != nil {
				return 0, err
			}
			total++
		}
	}
	return total, nil
}

// randomTimeAfter returns a time between start and end (or end if start is later).
func randomTimeAfter(rng *rand.Rand, start, end time.Time) time.Time {
	span := end.Sub(start)
	if span <= 0 {
		return end
	}
	return start.Add(time.Duration(rng.Int63n(int64(span))))
}

func parseSQLiteTime(s string) (time.Time, error) {
	for _, layout := range []string{sqliteTimeFmt, time.RFC3339, "2006-01-02 15:04:05.999999999-07:00"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognised time %q", s)
}

func slugify(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	dash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
