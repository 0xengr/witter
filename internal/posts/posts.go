// Package posts creates and lists posts.
package posts

import (
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/0xengr/witter/internal/platform/httpx"
	"github.com/0xengr/witter/internal/users"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Post is the JSON form of a posts row.
type Post struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

// Handler holds the shared database pool.
type Handler struct {
	db *pgxpool.Pool
}

// New builds a posts Handler.
func New(db *pgxpool.Pool) *Handler {
	return &Handler{db: db}
}

// Create saves a post by the authenticated caller; wrap with users.Auth.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {

	var in struct {
		Body string `json:"body"`
	}
	// Count runes, not bytes, so multi-byte text is limited correctly.
	err := httpx.Decode(w, r, &in)
	if n := utf8.RuneCountInString(in.Body); err != nil || n < 1 || n > 280 {
		httpx.Error(w, http.StatusBadRequest, "body must be 1 to 280 characters")
		return
	}

	// Author comes from Auth, not the request body.
	post := Post{
		UserID: users.ID(r.Context()),
		Body:   in.Body,
	}

	// id and created_at are set by Postgres; RETURNING scans them back.
	err = h.db.QueryRow(
		r.Context(),
		`INSERT INTO posts (user_id, body) VALUES ($1, $2) RETURNING id, created_at`,
		post.UserID, post.Body,
	).Scan(&post.ID, &post.CreatedAt)

	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	httpx.JSON(w, http.StatusCreated, post)
}

// List returns a user's newest posts (20 max) by {handle} URL segment.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	// Subquery resolves handle to id; DESC uses posts_user_id_id_idx.
	// An unknown handle yields an empty list, not a 404.
	rows, _ := h.db.Query(r.Context(),
		`SELECT id, user_id, body, created_at
		FROM posts
		WHERE user_id = (SELECT id FROM users WHERE handle = $1)
		ORDER BY id DESC
		LIMIT 20`,
		r.PathValue("handle"))

	// Columns map to Post fields by position; keep the SELECT order in sync.
	posts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Post])
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	// Always return {"posts": []}, even when empty.
	httpx.JSON(w, http.StatusOK, map[string]any{"posts": posts})

}
