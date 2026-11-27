// Package users is sign-up and bearer tokens
package users

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/0xengr/witter/internal/platform/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var validHandle = regexp.MustCompile(`^[a-z0-9_]{3,20}$`)

type Handler struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Handler {
	return &Handler{db: db}
}

// create signs a user up and answers with a token, shown once.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Handle string `json:"handle"`
	}

	if err := httpx.Decode(w, r, &in); err != nil || !validHandle.MatchString(in.Handle) {
		httpx.Error(w, http.StatusBadRequest, "handle must be 3 to 20 of a-z, 0-9 and _")
		return
	}

	// Store only the hash; the raw token is returned once and can't be recovered.
	b := make([]byte, 32)
	rand.Read(b)
	token := base64.RawURLEncoding.EncodeToString(b)
	hash := sha256.Sum256([]byte(token))

	var id int64
	err := h.db.QueryRow(
		r.Context(),
		`INSERT INTO users (handle, token_hash) VALUES ($1, $2) RETURNING id`,
		in.Handle, hash[:],
	).Scan(&id)

	var pgErr *pgconn.PgError

	// "23505" is Postgres' unique-violation code.
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		httpx.Error(w, http.StatusConflict, "handle already taken")
		return
	}

	if err != nil {
		httpx.ServerError(w, r, err)                                     // log
		httpx.Error(w, http.StatusInternalServerError, "internal error") // hide from client
		return
	}

	httpx.JSON(w, http.StatusCreated, map[string]any{"id": id, "handle": in.Handle, "token": token})
}

// ctxKey is the private context key for the authenticated user's ID.
type ctxKey struct{}

// Auth is middleware: it calls next only for a valid bearer token and
// stores the user's ID in the context, where ID reads it.
func (h *Handler) Auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Expect "Authorization: Bearer <token>".
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			httpx.Error(w, http.StatusUnauthorized, "missing bearer token")
			return
		}

		// Hash the token to match what Create stored.
		hash := sha256.Sum256([]byte(token))

		// The lookup verifies the token and returns the user ID.
		var id int64
		err := h.db.QueryRow(r.Context(), `SELECT id FROM users WHERE token_hash = $1`, hash[:]).Scan(&id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				httpx.Error(w, http.StatusUnauthorized, "invalid token")
				return
			}

			httpx.ServerError(w, r, err) // log and stop
			return
		}

		// Pass the ID to next via a copy of the request's context.
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, id)))

	}
}

// ID returns the user ID Auth stored, or 0 if there is none.
func ID(ctx context.Context) int64 {
	id, _ := ctx.Value(ctxKey{}).(int64)
	return id
}
