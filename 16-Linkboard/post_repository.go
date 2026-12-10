package main

import (
	"database/sql"
	"errors"
	"math"
	"strings"
	"time"
)

var (
	ErrDuplicateVote = errors.New("duplicate vote")
)

type Post struct {
	ID           int       `json:"id"`
	Title        string    `json:"title"`
	URL          string    `json:"url"`
	UserID       int       `json:"user_id"`
	UserName     string    `json:"user_name"`
	CreatedAt    time.Time `json:"created_at"`
	CommentCount int       `json:"comment_count"`
	VoteCount    int       `json:"vote_count"`
	TotalRecords int       `json:"total_records"`
}

type Comment struct {
	ID        int       `json:"id"`
	Body      string    `json:"body"`
	UserID    int       `json:"user_id"`
	PostID    int       `json:"post_id"`
	UserName  string    `json:"user_name"`
	CreatedAt time.Time `json:"created_at"`
}

type Filter struct {
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
	OrderBy  string `json:"order_by"`
	Query    string `json:"query"`
}

func (f Filter) Validate() error {
	if f.PageSize <= 0 || f.PageSize > 100 {
		return errors.New("page size must be between 1 and 100")
	}
	if f.Page <= 0 {
		return errors.New("page must be greater than zero")
	}
	return nil
}

type Metadata struct {
	CurrentPage  int `json:"current_page"`
	PageSize     int `json:"page_size"`
	FirstPage    int `json:"first_page"`
	NextPage     int `json:"next_page"`
	PreviousPage int `json:"previous_page"`
	LastPage     int `json:"last_page"`
	TotalRecords int `json:"total_records"`
}

// pagination bar UI info
func calculateMetadata(totalRecords, page, pageSize int) Metadata {
	if totalRecords == 0 {
		return Metadata{}
	}
	metadata := Metadata{
		CurrentPage:  page,
		PageSize:     pageSize,
		FirstPage:    1,
		LastPage:     int(math.Ceil(float64(totalRecords) / float64(pageSize))),
		TotalRecords: totalRecords,
	}

	metadata.NextPage = metadata.CurrentPage + 1
	metadata.PreviousPage = metadata.CurrentPage - 1
	if metadata.CurrentPage <= metadata.FirstPage {
		metadata.PreviousPage = 0
	}
	if metadata.CurrentPage >= metadata.LastPage {
		metadata.NextPage = 0
	}
	return metadata
}

type PostRepository interface {
	CreatePost(title, url string, userID int) (int, error)
	AddComment(userID, postID int, body string) (int, error)
	AddVote(userID, postID int) error
	GetAll(filter Filter) ([]Post, Metadata, error)
	GetByID(id int) (*Post, error)
	GetComments(postID int) ([]Comment, error)
}

type SQLPostRepository struct {
	db *sql.DB
}

func (S *SQLPostRepository) CreatePost(title, url string, userID int) (int, error) {
	const insertPost = "INSERT INTO posts (title, url, user_id) VALUES (?, ?, ?)"
	result, err := S.db.Exec(insertPost, title, url, userID)
	if err != nil {
		return 0, err
	}

	postID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(postID), nil
}

func (S *SQLPostRepository) AddComment(userID, postID int, body string) (int, error) {
	const insertComment = "INSERT INTO comments (body, user_id, post_id) VALUES (?, ?, ?)"
	result, err := S.db.Exec(insertComment, body, userID, postID)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

func (S *SQLPostRepository) AddVote(userID, postID int) error {
	const addVote = "INSERT INTO votes (user_id, post_id) VALUES (?, ?)"
	_, err := S.db.Exec(addVote, userID, postID)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") ||
			strings.Contains(err.Error(), "PRIMARY KEY constraint failed") {
			return ErrDuplicateVote
		}
		return err
	}
	return nil
}

func (S *SQLPostRepository) GetAll(filter Filter) ([]Post, Metadata, error) {
	if err := filter.Validate(); err != nil {
		return nil, Metadata{}, err
	}

	baseQuery := `
SELECT
COUNT(*) OVER() AS total_records,
p.id, p.title, p.url, p.user_id, p.created_at,
u.name as user_name,
COUNT(DISTINCT c.id) AS comment_count,
COUNT(DISTINCT v.user_id) AS vote_count
FROM posts p
LEFT JOIN users u ON p.user_id = u.id
LEFT JOIN comments c ON p.id = c.post_id
LEFT JOIN votes v ON p.id = v.post_id
`
	var args []any

	if filter.Query != "" {
		baseQuery += " WHERE LOWER(p.title) LIKE ?"
		// %query% - contain query anywhere in the title
		args = append(args, "%"+strings.ToLower(filter.Query)+"%")
	}

	// WHERE must come before GROUP BY
	baseQuery += " GROUP BY p.id, p.title, p.url, p.user_id, p.created_at, u.name"

	if filter.OrderBy == "popular" {
		baseQuery += " ORDER BY vote_count DESC, p.created_at DESC"
	} else {
		baseQuery += " ORDER BY p.created_at DESC"
	}

	limit := filter.PageSize
	offset := (filter.Page - 1) * filter.PageSize
	// OFFSET - How many rows to skip from the beginning before starting to return rows for this page
	baseQuery += " LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := S.db.Query(baseQuery, args...)
	if err != nil {
		return nil, Metadata{}, err
	}
	defer rows.Close()
	var posts []Post
	var totalRecords int

	for rows.Next() {
		var post Post
		err := rows.Scan(&totalRecords, &post.ID, &post.Title, &post.URL, &post.UserID,
			&post.CreatedAt, &post.UserName, &post.CommentCount, &post.VoteCount)
		if err != nil {
			return nil, Metadata{}, err
		}
		post.TotalRecords = totalRecords
		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, Metadata{}, err
	}

	if len(posts) == 0 {
		return []Post{}, Metadata{}, nil
	}

	metadata := calculateMetadata(totalRecords, filter.Page, filter.PageSize)
	return posts, metadata, err
}

func (S *SQLPostRepository) GetByID(id int) (*Post, error) {
	query := `
SELECT p.id, p.title, p.url, p.user_id, p.created_at,
u.name as user_name,
COUNT(DISTINCT c.id) AS comment_count,
COUNT(DISTINCT v.user_id) AS vote_count
FROM posts p
LEFT JOIN users u ON p.user_id = u.id
LEFT JOIN comments c ON p.id = c.post_id
LEFT JOIN votes v ON p.id = v.post_id
WHERE p.id = ?
GROUP BY p.id, p.title, p.url, p.user_id, p.created_at, u.name
`
	row := S.db.QueryRow(query, id)
	var post Post
	err := row.Scan(&post.ID, &post.Title, &post.URL, &post.UserID, &post.CreatedAt, &post.UserName, &post.CommentCount, &post.VoteCount)

	if err != nil {
		return nil, err
	}
	return &post, nil
}

func (S *SQLPostRepository) GetComments(postID int) ([]Comment, error) {
	query := `
SELECT c.id, c.body, c.user_id, c.post_id, c.created_at, u.name as user_name
FROM comments c
LEFT JOIN users u ON c.user_id = u.id
WHERE c.post_id = ?
ORDER BY c.created_at ASC
`
	rows, err := S.db.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var comment Comment
		err := rows.Scan(&comment.ID, &comment.Body, &comment.UserID, &comment.PostID, &comment.CreatedAt, &comment.UserName)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return comments, nil
}

func NewSQLPostRepository(db *sql.DB) *SQLPostRepository {
	return &SQLPostRepository{db: db}
}
