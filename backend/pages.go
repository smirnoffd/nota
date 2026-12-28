package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

var errParentNotFound = errors.New("parent page not found")
var errPageCycle = errors.New("a page cannot be moved below itself")

const trashedRootCondition = `p.deleted_at IS NOT NULL AND (p.parent_id IS NULL OR NOT EXISTS (
	SELECT 1 FROM pages parent WHERE parent.id = p.parent_id AND parent.deleted_at IS NOT NULL
))`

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
	rows, err := s.db.QueryContext(r.Context(), "SELECT id, parent_id, title, is_folder, icon_type, icon_value, cover_type, cover_value, updated_at FROM pages WHERE deleted_at IS NULL ORDER BY parent_id, title COLLATE NOCASE")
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
	err := s.db.QueryRowContext(ctx, "SELECT id, parent_id, title, is_folder, icon_type, icon_value, cover_type, cover_value, content, updated_at FROM pages WHERE id = ? AND deleted_at IS NULL", id).Scan(&item.ID, &parent, &item.Title, &isFolder, &item.IconType, &item.IconValue, &item.CoverType, &item.CoverValue, &content, &item.UpdatedAt)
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
		err := s.db.QueryRowContext(r.Context(), "SELECT 1 FROM pages WHERE id = ? AND deleted_at IS NULL", *request.ParentID).Scan(&exists)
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
		WHERE id = ? AND deleted_at IS NULL`, parentID, title, string(content), extractText(string(content)), iconType, iconValue, coverType, coverValue, id); err != nil {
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
	err := tx.QueryRowContext(ctx, "SELECT 1 FROM pages WHERE id = ? AND deleted_at IS NULL", *parentID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return errParentNotFound
	}
	if err != nil {
		return err
	}
	var cycle int
	err = tx.QueryRowContext(ctx, `WITH RECURSIVE descendants(id) AS (
		SELECT id FROM pages WHERE id = ? AND deleted_at IS NULL
		UNION ALL
		SELECT p.id FROM pages p JOIN descendants d ON p.parent_id = d.id WHERE p.deleted_at IS NULL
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
	if _, err := s.loadPage(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "page not found")
		} else {
			writeError(w, http.StatusInternalServerError, "could not load page")
		}
		return
	}
	deletedAt := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := s.db.ExecContext(r.Context(), `WITH RECURSIVE descendants(id) AS (
		SELECT id FROM pages WHERE id = ?
		UNION ALL
		SELECT p.id FROM pages p JOIN descendants d ON p.parent_id = d.id WHERE p.deleted_at IS NULL
	)
	UPDATE pages SET deleted_at = ?, updated_at = CURRENT_TIMESTAMP
	WHERE id IN (SELECT id FROM descendants) AND deleted_at IS NULL`, id, deletedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not move page to trash")
		return
	}
	updated, err := result.RowsAffected()
	if err != nil || updated == 0 {
		writeError(w, http.StatusNotFound, "page not found")
		return
	}
	s.info("page moved to trash", "page_id", id)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

type copyPageRow struct {
	ID          int64
	ParentID    sql.NullInt64
	Title       string
	Content     string
	ContentText string
	IsFolder    int
	IconType    string
	IconValue   string
	CoverType   string
	CoverValue  string
	Depth       int
}

func (s *server) copyPage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePageID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid page id")
		return
	}
	source, err := s.loadPage(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "page not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load page")
		return
	}
	copyTitle, err := normalizeTitle(source.Title + " (копия)")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	rows, err := s.db.QueryContext(r.Context(), `WITH RECURSIVE tree(id, parent_id, title, content, content_text, is_folder, icon_type, icon_value, cover_type, cover_value, depth) AS (
		SELECT id, parent_id, title, content, content_text, is_folder, icon_type, icon_value, cover_type, cover_value, 0
		FROM pages WHERE id = ? AND deleted_at IS NULL
		UNION ALL
		SELECT p.id, p.parent_id, p.title, p.content, p.content_text, p.is_folder, p.icon_type, p.icon_value, p.cover_type, p.cover_value, t.depth + 1
		FROM pages p JOIN tree t ON p.parent_id = t.id WHERE p.deleted_at IS NULL
	)
	SELECT id, parent_id, title, content, content_text, is_folder, icon_type, icon_value, cover_type, cover_value, depth
	FROM tree ORDER BY depth, id`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not copy page")
		return
	}
	items := make([]copyPageRow, 0)
	for rows.Next() {
		var item copyPageRow
		if err := rows.Scan(&item.ID, &item.ParentID, &item.Title, &item.Content, &item.ContentText, &item.IsFolder, &item.IconType, &item.IconValue, &item.CoverType, &item.CoverValue, &item.Depth); err != nil {
			rows.Close()
			writeError(w, http.StatusInternalServerError, "could not copy page")
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		writeError(w, http.StatusInternalServerError, "could not copy page")
		return
	}
	rows.Close()
	if len(items) == 0 {
		writeError(w, http.StatusNotFound, "page not found")
		return
	}

	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not copy page")
		return
	}
	defer tx.Rollback()
	idMap := make(map[int64]int64, len(items))
	var copiedRoot int64
	for _, item := range items {
		var parentID any
		if item.Depth == 0 {
			if item.ParentID.Valid {
				parentID = item.ParentID.Int64
			}
		} else {
			if !item.ParentID.Valid {
				writeError(w, http.StatusInternalServerError, "could not copy page")
				return
			}
			mapped, ok := idMap[item.ParentID.Int64]
			if !ok {
				writeError(w, http.StatusInternalServerError, "could not copy page")
				return
			}
			parentID = mapped
		}
		title := item.Title
		if item.Depth == 0 {
			title = copyTitle
		}
		result, err := tx.ExecContext(r.Context(), `INSERT INTO pages(parent_id, title, content, content_text, is_folder, icon_type, icon_value, cover_type, cover_value)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, parentID, title, item.Content, item.ContentText, item.IsFolder, item.IconType, item.IconValue, item.CoverType, item.CoverValue)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not copy page")
			return
		}
		newID, err := result.LastInsertId()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not copy page")
			return
		}
		idMap[item.ID] = newID
		if item.Depth == 0 {
			copiedRoot = newID
		}
	}
	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not copy page")
		return
	}
	created, err := s.loadPage(r.Context(), copiedRoot)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not copy page")
		return
	}
	s.info("page copied", "page_id", id, "copy_id", copiedRoot, "title", created.Title)
	writeJSON(w, http.StatusCreated, created)
}

func (s *server) listTrashedPages(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT p.id, p.parent_id, p.title, p.is_folder, p.icon_type, p.icon_value, p.cover_type, p.cover_value, p.updated_at
		FROM pages p WHERE `+trashedRootCondition+` ORDER BY p.deleted_at DESC, p.title COLLATE NOCASE`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list trash")
		return
	}
	defer rows.Close()
	pages := make([]page, 0)
	for rows.Next() {
		var item page
		var parent sql.NullInt64
		var isFolder int
		if err := rows.Scan(&item.ID, &parent, &item.Title, &isFolder, &item.IconType, &item.IconValue, &item.CoverType, &item.CoverValue, &item.UpdatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "could not list trash")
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
		writeError(w, http.StatusInternalServerError, "could not list trash")
		return
	}
	writeJSON(w, http.StatusOK, pages)
}

func (s *server) loadTrashedRoot(ctx context.Context, id int64) (string, error) {
	var deletedAt string
	err := s.db.QueryRowContext(ctx, "SELECT p.deleted_at FROM pages p WHERE p.id = ? AND "+trashedRootCondition, id).Scan(&deletedAt)
	return deletedAt, err
}

func (s *server) restorePage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePageID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid page id")
		return
	}
	deletedAt, err := s.loadTrashedRoot(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "trashed page not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load trashed page")
		return
	}
	result, err := s.db.ExecContext(r.Context(), `WITH RECURSIVE descendants(id) AS (
		SELECT id FROM pages WHERE id = ?
		UNION ALL
		SELECT p.id FROM pages p JOIN descendants d ON p.parent_id = d.id
	)
	UPDATE pages SET deleted_at = NULL, updated_at = CURRENT_TIMESTAMP
	WHERE deleted_at = ? AND id IN (SELECT id FROM descendants)`, id, deletedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not restore page")
		return
	}
	restored, err := result.RowsAffected()
	if err != nil || restored == 0 {
		writeError(w, http.StatusNotFound, "trashed page not found")
		return
	}
	s.info("page restored", "page_id", id)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *server) permanentlyDeletePage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePageID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid page id")
		return
	}
	if _, err := s.loadTrashedRoot(r.Context(), id); errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "trashed page not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load trashed page")
		return
	}
	result, err := s.db.ExecContext(r.Context(), "DELETE FROM pages WHERE id = ?", id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not permanently delete page")
		return
	}
	deleted, err := result.RowsAffected()
	if err != nil || deleted == 0 {
		writeError(w, http.StatusNotFound, "trashed page not found")
		return
	}
	s.info("page permanently deleted", "page_id", id)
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
		WHERE pages_fts MATCH ? AND p.deleted_at IS NULL ORDER BY rank LIMIT 30`, makeFTSQuery(query))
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
