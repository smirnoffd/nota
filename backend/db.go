package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

var defaultContent = json.RawMessage(`{"type":"doc","content":[{"type":"paragraph"}]}`)

type user struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

type page struct {
	ID         int64           `json:"id"`
	ParentID   *int64          `json:"parent_id"`
	Title      string          `json:"title"`
	IsFolder   bool            `json:"is_folder"`
	IconType   string          `json:"icon_type"`
	IconValue  string          `json:"icon_value"`
	CoverType  string          `json:"cover_type"`
	CoverValue string          `json:"cover_value"`
	Content    json.RawMessage `json:"content,omitempty"`
	UpdatedAt  string          `json:"updated_at"`
}

func ensureAdmin(ctx context.Context, db *sql.DB) error {
	var count int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		password := os.Getenv("NOTA_ADMIN_PASSWORD")
		if err := validateAdminPassword(password); err != nil {
			return err
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		_, err = db.ExecContext(ctx, "INSERT INTO users(username, password_hash) VALUES (?, ?)", "admin", string(hash))
		return err
	}

	var passwordHash string
	err := db.QueryRowContext(ctx, "SELECT password_hash FROM users WHERE username = ?", "admin").Scan(&passwordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte("admin123")) != nil {
		return nil
	}

	password := os.Getenv("NOTA_ADMIN_PASSWORD")
	if password == "" {
		return errors.New("legacy default admin password detected; set NOTA_ADMIN_PASSWORD to a strong password")
	}
	if err := validateAdminPassword(password); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if _, err = db.ExecContext(ctx, "UPDATE users SET password_hash = ? WHERE username = ?", string(hash), "admin"); err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, "DELETE FROM sessions")
	return err
}

func validateAdminPassword(password string) error {
	if len(password) < 12 {
		return errors.New("NOTA_ADMIN_PASSWORD must contain at least 12 characters")
	}
	if len(password) > 72 {
		return errors.New("NOTA_ADMIN_PASSWORD must contain at most 72 bytes")
	}
	if password == "admin123" {
		return errors.New("NOTA_ADMIN_PASSWORD cannot be the legacy default password")
	}
	return nil
}

func readJSON(w http.ResponseWriter, r *http.Request, destination any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(destination); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Error("could not encode response", "error", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	if status >= 500 {
		slog.Error("request failed", "status", status, "error", message)
	} else {
		slog.Debug("request rejected", "status", status, "error", message)
	}
	writeJSON(w, status, map[string]string{"error": message})
}

func parsePageID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid page id")
	}
	return id, nil
}

func normalizeTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return "", errors.New("title cannot be empty")
	}
	if len(title) > 300 {
		return "", errors.New("title is too long")
	}
	return title, nil
}

func validateContent(content json.RawMessage) error {
	if len(content) == 0 || string(content) == "null" {
		return errors.New("content must be a Tiptap JSON object")
	}
	var value any
	if err := json.Unmarshal(content, &value); err != nil {
		return errors.New("content must be valid JSON")
	}
	object, ok := value.(map[string]any)
	if !ok {
		return errors.New("content must be a Tiptap JSON object")
	}
	if object["type"] != "doc" {
		return errors.New("content must have type doc")
	}
	return validateTiptapValue(value, 0)
}

func extractText(content string) string {
	var value any
	if err := json.Unmarshal([]byte(content), &value); err != nil {
		return ""
	}
	parts := make([]string, 0)
	var walk func(any)
	walk = func(current any) {
		switch node := current.(type) {
		case map[string]any:
			if nodeType, ok := node["type"].(string); ok && nodeType == "text" {
				if text, ok := node["text"].(string); ok {
					parts = append(parts, text)
				}
			}
			for _, child := range node {
				walk(child)
			}
		case []any:
			for _, child := range node {
				walk(child)
			}
		}
	}
	walk(value)
	return strings.Join(parts, " ")
}
