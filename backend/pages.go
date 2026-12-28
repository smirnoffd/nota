package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

var errParentNotFound = errors.New("parent page not found")
var errPageCycle = errors.New("a page cannot be moved below itself")

type searchResult struct {
	ID         int64  `json:"id"`
	ParentID   *int64 `json:"parent_id"`
	Title      string `json:"title"`
	IsFolder   bool   `json:"is_folder"`
	IconType   string `json:"icon_type"`
	IconValue  string `json:"icon_value"`
	CoverType  string `json:"cover_type"`
	CoverValue string `json:"cover_value"`
	UpdatedAt  string `json:"updated_at"`
	Snippet    string `json:"snippet"`
}

func (s *server) listPages(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(r.Context(), "SELECT id, parent_id, title, is_folder, icon_type, icon_value, cover_type, cover_value, updated_at FROM pages ORDER BY parent_id, title COLLATE NOCASE")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list pages")
		return
	}
	defer rows.Close()

	pages := make([]page, 0)
	for rows.Next() {
		var item page
		var parent sql.NullInt64
		var isFolder int
		if err := rows.Scan(&item.ID, &parent, &item.Title, &isFolder, &item.IconType, &item.IconValue, &item.CoverType, &item.CoverValue, &item.UpdatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "could not list pages")
			return
		}
		if parent.Valid {
			value := parent.Int64
			item.ParentID = &value
		}
		item.IsFolder = isFolder != 0
		pages = append(pages, item)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not list pages")
		return
	}
	writeJSON(w, http.StatusOK, pages)
}

func (s *server) loadPage(ctx context.Context, id int64) (page, error) {
	var item page
	var parent sql.NullInt64
	var content string
	var isFolder int
	err := s.db.QueryRowContext(ctx, "SELECT id, parent_id, title, is_folder, icon_type, icon_value, cover_type, cover_value, content, updated_at FROM pages WHERE id = ?", id).Scan(&item.ID, &parent, &item.Title, &isFolder, &item.IconType, &item.IconValue, &item.CoverType, &item.CoverValue, &content, &item.UpdatedAt)
	if err != nil {
		return page{}, err
	}
	if parent.Valid {
		value := parent.Int64
		item.ParentID = &value
	}
	item.IsFolder = isFolder != 0
	item.Content = json.RawMessage(content)
	if !json.Valid(item.Content) {
		item.Content = defaultContent
	}
	return item, nil
}

func (s *server) getPage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePageID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid page id")
		return
	}
	item, err := s.loadPage(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "page not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load page")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *server) createPage(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Title      string          `json:"title"`
		ParentID   *int64          `json:"parent_id"`
		Content    json.RawMessage `json:"content"`
		IsFolder   bool            `json:"is_folder"`
		IconType   string          `json:"icon_type"`
		IconValue  string          `json:"icon_value"`
		CoverType  string          `json:"cover_type"`
		CoverValue string          `json:"cover_value"`
	}
	if !readJSON(w, r, &request) {
		return
	}
	title, err := normalizeTitle(request.Title)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	content := request.Content
	if request.IsFolder || len(content) == 0 {
		content = defaultContent
	}
	if err := validateContent(content); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if request.IconType == "" {
		request.IconType = "none"
	}
	if request.CoverType == "" {
		request.CoverType = "none"
	}
	if err := validateFolderAssets(r.Context(), s.db, request.IsFolder, request.IconType, request.IconValue, request.CoverType, request.CoverValue); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if request.ParentID != nil {
		var exists int
		err := s.db.QueryRowContext(r.Context(), "SELECT 1 FROM pages WHERE id = ?", *request.ParentID).Scan(&exists)
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusBadRequest, errParentNotFound.Error())
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not create page")
			return
		}
	}

	contentText := ""
	if !request.IsFolder {
		contentText = extractText(string(content))
	}
	isFolder := 0
	if request.IsFolder {
		isFolder = 1
	}
	result, err := s.db.ExecContext(r.Context(), `INSERT INTO pages(parent_id, title, content, content_text, is_folder, icon_type, icon_value, cover_type, cover_value)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, request.ParentID, title, string(content), contentText, isFolder, request.IconType, request.IconValue, request.CoverType, request.CoverValue)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create page")
		return
	}
	id, err := result.LastInsertId()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create page")
		return
	}
	item, err := s.loadPage(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create page")
		return
	}
	s.info("page created", "page_id", id, "title", item.Title, "is_folder", item.IsFolder)
	writeJSON(w, http.StatusCreated, item)
}

func (s *server) updatePage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePageID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid page id")
		return
	}
	existing, err := s.loadPage(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "page not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load page")
		return
	}

	var request struct {
		Title      *string         `json:"title"`
		Content    json.RawMessage `json:"content"`
		ParentID   json.RawMessage `json:"parent_id"`
		IconType   *string         `json:"icon_type"`
		IconValue  *string         `json:"icon_value"`
		CoverType  *string         `json:"cover_type"`
		CoverValue *string         `json:"cover_value"`
	}
	if !readJSON(w, r, &request) {
		return
	}

	title := existing.Title
	if request.Title != nil {
		title, err = normalizeTitle(*request.Title)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	content := existing.Content
	if len(request.Content) > 0 {
		if err := validateContent(request.Content); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		content = request.Content
	}

	iconType := existing.IconType
	iconValue := existing.IconValue
	if request.IconType != nil {
		iconType = *request.IconType
	}
	if request.IconValue != nil {
		iconValue = *request.IconValue
	}
	coverType := existing.CoverType
	coverValue := existing.CoverValue
	if request.CoverType != nil {
		coverType = *request.CoverType
	}
	if request.CoverValue != nil {
		coverValue = *request.CoverValue
	}
	if err := validateFolderAssets(r.Context(), s.db, existing.IsFolder, iconType, iconValue, coverType, coverValue); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	parentID := existing.ParentID
	parentChanged := len(request.ParentID) > 0
	if parentChanged {
		if strings.TrimSpace(string(request.ParentID)) == "null" {
			parentID = nil
		} else {
			var value int64
			if err := json.Unmarshal(request.ParentID, &value); err != nil || value <= 0 {
				writeError(w, http.StatusBadRequest, "parent_id must be a page id or null")
				return
			}
			parentID = &value
		}
	}

	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not update page")
		return
	}
	defer tx.Rollback()
	if parentChanged {
		if err := validateParent(r.Context(), tx, id, parentID); err != nil {
			if errors.Is(err, errParentNotFound) || errors.Is(err, errPageCycle) {
				writeError(w, http.StatusBadRequest, err.Error())
			} else {
				writeError(w, http.StatusInternalServerError, "could not update page")
			}
			return
		}
	}
	if _, err := tx.ExecContext(r.Context(), `UPDATE pages
		SET parent_id = ?, title = ?, content = ?, content_text = ?, icon_type = ?, icon_value = ?, cover_type = ?, cover_value = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?`, parentID, title, string(content), extractText(string(content)), iconType, iconValue, coverType, coverValue, id); err != nil {
		writeError(w, http.StatusInternalServerError, "could not update page")
		return
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not update page")
		return
	}
	item, err := s.loadPage(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not update page")
		return
	}
	s.info("page updated", "page_id", id, "title", item.Title, "parent_changed", parentChanged)
	writeJSON(w, http.StatusOK, item)
}

func validateParent(ctx context.Context, tx *sql.Tx, pageID int64, parentID *int64) error {
	if parentID == nil {
		return nil
	}
	var exists int
	err := tx.QueryRowContext(ctx, "SELECT 1 FROM pages WHERE id = ?", *parentID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return errParentNotFound
	}
	if err != nil {
		return err
	}
	var cycle int
	err = tx.QueryRowContext(ctx, `WITH RECURSIVE descendants(id) AS (
		SELECT id FROM pages WHERE id = ?
		UNION ALL
		SELECT p.id FROM pages p JOIN descendants d ON p.parent_id = d.id
	) SELECT 1 FROM descendants WHERE id = ? LIMIT 1`, pageID, *parentID).Scan(&cycle)
	if err == nil {
		return errPageCycle
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	return err
}

func (s *server) deletePage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePageID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid page id")
		return
	}
	result, err := s.db.ExecContext(r.Context(), "DELETE FROM pages WHERE id = ?", id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not delete page")
		return
	}
	deleted, err := result.RowsAffected()
	if err != nil || deleted == 0 {
		writeError(w, http.StatusNotFound, "page not found")
		return
	}
	s.info("page deleted", "page_id", id)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *server) searchPages(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		writeJSON(w, http.StatusOK, []searchResult{})
		return
	}
	rows, err := s.db.QueryContext(r.Context(), `SELECT p.id, p.parent_id, p.title, p.is_folder, p.icon_type, p.icon_value, p.cover_type, p.cover_value, p.updated_at,
		snippet(pages_fts, 1, '', '', '…', 24)
		FROM pages_fts JOIN pages p ON p.id = pages_fts.rowid
		WHERE pages_fts MATCH ? ORDER BY rank LIMIT 30`, makeFTSQuery(query))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "search failed")
		return
	}
	defer rows.Close()

	results := make([]searchResult, 0)
	for rows.Next() {
		var item searchResult
		var parent sql.NullInt64
		var isFolder int
		if err := rows.Scan(&item.ID, &parent, &item.Title, &isFolder, &item.IconType, &item.IconValue, &item.CoverType, &item.CoverValue, &item.UpdatedAt, &item.Snippet); err != nil {
			writeError(w, http.StatusInternalServerError, "search failed")
			return
		}
		if parent.Valid {
			value := parent.Int64
			item.ParentID = &value
		}
		item.IsFolder = isFolder != 0
		results = append(results, item)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "search failed")
		return
	}
	writeJSON(w, http.StatusOK, results)
}

func makeFTSQuery(query string) string {
	terms := strings.Fields(query)
	for index, term := range terms {
		terms[index] = `"` + strings.ReplaceAll(term, `"`, `""`) + `"`
	}
	return strings.Join(terms, " AND ")
}
