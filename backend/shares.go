package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

type share struct {
	Token          string `json:"token"`
	PageID         int64  `json:"page_id"`
	Permission     string `json:"permission"`
	CreatedAt      string `json:"created_at"`
	TargetIsFolder bool   `json:"-"`
}

type sharedPayload struct {
	Token      string `json:"token"`
	Permission string `json:"permission"`
	Target     page   `json:"target"`
	Pages      []page `json:"pages"`
}

type shareUpdateRequest struct {
	Title      *string         `json:"title"`
	Content    json.RawMessage `json:"content"`
	ParentID   json.RawMessage `json:"parent_id"`
	IconType   *string         `json:"icon_type"`
	IconValue  *string         `json:"icon_value"`
	CoverType  *string         `json:"cover_type"`
	CoverValue *string         `json:"cover_value"`
}

type shareCreateRequest struct {
	Title      string          `json:"title"`
	ParentID   *int64          `json:"parent_id"`
	Content    json.RawMessage `json:"content"`
	IsFolder   bool            `json:"is_folder"`
	IconType   string          `json:"icon_type"`
	IconValue  string          `json:"icon_value"`
	CoverType  string          `json:"cover_type"`
	CoverValue string          `json:"cover_value"`
}

func newShareToken() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	value := hex.EncodeToString(bytes)
	return value[0:8] + "-" + value[8:12] + "-" + value[12:16] + "-" + value[16:20] + "-" + value[20:32], nil
}

func (s *server) getShare(ctx context.Context, token string) (share, error) {
	var result share
	var targetIsFolder int
	err := s.db.QueryRowContext(ctx, `SELECT s.token, s.page_id, s.permission, s.created_at, p.is_folder
		FROM shares s JOIN pages p ON p.id = s.page_id WHERE s.token = ? AND p.deleted_at IS NULL`, token).Scan(&result.Token, &result.PageID, &result.Permission, &result.CreatedAt, &targetIsFolder)
	result.TargetIsFolder = targetIsFolder != 0
	return result, err
}

func (s *server) createShare(w http.ResponseWriter, r *http.Request) {
	pageID, err := parsePageID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid page id")
		return
	}
	if _, err := s.loadPage(r.Context(), pageID); err != nil {
		writeError(w, http.StatusNotFound, "page not found")
		return
	}
	var request struct {
		Permission string `json:"permission"`
	}
	if !readJSON(w, r, &request) {
		return
	}
	if request.Permission == "" {
		request.Permission = "read"
	}
	if request.Permission != "read" && request.Permission != "write" {
		writeError(w, http.StatusBadRequest, "permission must be read or write")
		return
	}
	token, err := newShareToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create share")
		return
	}
	result, err := s.db.ExecContext(r.Context(), "INSERT INTO shares(token, page_id, permission) VALUES (?, ?, ?)", token, pageID, request.Permission)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create share")
		return
	}
	id, err := result.LastInsertId()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create share")
		return
	}
	var created share
	err = s.db.QueryRowContext(r.Context(), "SELECT token, page_id, permission, created_at FROM shares WHERE id = ?", id).Scan(&created.Token, &created.PageID, &created.Permission, &created.CreatedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create share")
		return
	}
	s.info("share created", "page_id", pageID, "permission", request.Permission)
	writeJSON(w, http.StatusCreated, created)
}

func (s *server) listShares(w http.ResponseWriter, r *http.Request) {
	pageID, err := parsePageID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid page id")
		return
	}
	rows, err := s.db.QueryContext(r.Context(), "SELECT token, page_id, permission, created_at FROM shares WHERE page_id = ? ORDER BY created_at DESC", pageID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list shares")
		return
	}
	defer rows.Close()
	shares := make([]share, 0)
	for rows.Next() {
		var item share
		if err := rows.Scan(&item.Token, &item.PageID, &item.Permission, &item.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "could not list shares")
			return
		}
		shares = append(shares, item)
	}
	writeJSON(w, http.StatusOK, shares)
}

func (s *server) revokeShare(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimSpace(r.PathValue("token"))
	if token == "" {
		writeError(w, http.StatusBadRequest, "invalid share token")
		return
	}
	result, err := s.db.ExecContext(r.Context(), "DELETE FROM shares WHERE token = ?", token)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not revoke share")
		return
	}
	deleted, err := result.RowsAffected()
	if err != nil || deleted == 0 {
		writeError(w, http.StatusNotFound, "share not found")
		return
	}
	s.info("share revoked")
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *server) sharedPages(ctx context.Context, item share) ([]page, error) {
	query := `SELECT id, parent_id, title, is_folder, icon_type, icon_value, cover_type, cover_value, updated_at
		FROM pages WHERE id = ? AND deleted_at IS NULL`
	args := []any{item.PageID}
	if item.TargetIsFolder {
		query = `WITH RECURSIVE scoped(id) AS (
			SELECT id FROM pages WHERE id = ? AND deleted_at IS NULL
			UNION ALL
			SELECT p.id FROM pages p JOIN scoped s ON p.parent_id = s.id WHERE p.deleted_at IS NULL
		) SELECT id, parent_id, title, is_folder, icon_type, icon_value, cover_type, cover_value, updated_at
		FROM pages WHERE id IN (SELECT id FROM scoped) AND deleted_at IS NULL`
	}
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	pages := make([]page, 0)
	ids := make(map[int64]struct{})
	for rows.Next() {
		var itemPage page
		var parent sql.NullInt64
		var isFolder int
		if err := rows.Scan(&itemPage.ID, &parent, &itemPage.Title, &isFolder, &itemPage.IconType, &itemPage.IconValue, &itemPage.CoverType, &itemPage.CoverValue, &itemPage.UpdatedAt); err != nil {
			return nil, err
		}
		itemPage.IsFolder = isFolder != 0
		if parent.Valid {
			value := parent.Int64
			itemPage.ParentID = &value
		}
		ids[itemPage.ID] = struct{}{}
		pages = append(pages, itemPage)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for index := range pages {
		if pages[index].ParentID != nil {
			if _, ok := ids[*pages[index].ParentID]; !ok {
				pages[index].ParentID = nil
			}
		}
	}
	return pages, nil
}

func (s *server) sharedPageAllowed(ctx context.Context, item share, pageID int64) (bool, error) {
	if !item.TargetIsFolder {
		return pageID == item.PageID, nil
	}
	var allowed int
	err := s.db.QueryRowContext(ctx, `WITH RECURSIVE scoped(id) AS (
		SELECT id FROM pages WHERE id = ? AND deleted_at IS NULL
		UNION ALL
		SELECT p.id FROM pages p JOIN scoped s ON p.parent_id = s.id WHERE p.deleted_at IS NULL
	) SELECT 1 FROM scoped WHERE id = ?`, item.PageID, pageID).Scan(&allowed)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (s *server) publicShare(w http.ResponseWriter, r *http.Request) {
	item, err := s.getShare(r.Context(), r.PathValue("token"))
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "share not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load share")
		return
	}
	target, err := s.loadPage(r.Context(), item.PageID)
	if err != nil {
		writeError(w, http.StatusNotFound, "shared page not found")
		return
	}
	target.ParentID = nil
	pages, err := s.sharedPages(r.Context(), item)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load shared pages")
		return
	}
	writeJSON(w, http.StatusOK, sharedPayload{Token: item.Token, Permission: item.Permission, Target: target, Pages: pages})
}

func (s *server) publicSharePage(w http.ResponseWriter, r *http.Request) {
	item, err := s.getShare(r.Context(), r.PathValue("token"))
	if err != nil {
		writeError(w, http.StatusNotFound, "share not found")
		return
	}
	pageID, err := parsePageID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid page id")
		return
	}
	allowed, err := s.sharedPageAllowed(r.Context(), item, pageID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not check share scope")
		return
	}
	if !allowed {
		writeError(w, http.StatusNotFound, "page not found")
		return
	}
	sharedPage, err := s.loadPage(r.Context(), pageID)
	if err != nil {
		writeError(w, http.StatusNotFound, "page not found")
		return
	}
	if sharedPage.ID == item.PageID {
		sharedPage.ParentID = nil
	}
	writeJSON(w, http.StatusOK, sharedPage)
}

func (s *server) publicShareUpdate(w http.ResponseWriter, r *http.Request) {
	item, err := s.getShare(r.Context(), r.PathValue("token"))
	if err != nil {
		writeError(w, http.StatusNotFound, "share not found")
		return
	}
	if item.Permission != "write" {
		writeError(w, http.StatusForbidden, "read-only share")
		return
	}
	pageID, err := parsePageID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid page id")
		return
	}
	allowed, err := s.sharedPageAllowed(r.Context(), item, pageID)
	if err != nil || !allowed {
		writeError(w, http.StatusNotFound, "page not found")
		return
	}
	existing, err := s.loadPage(r.Context(), pageID)
	if err != nil {
		writeError(w, http.StatusNotFound, "page not found")
		return
	}
	var request shareUpdateRequest
	if !readJSON(w, r, &request) {
		return
	}
	if len(request.ParentID) > 0 {
		writeError(w, http.StatusBadRequest, "moving pages is not allowed through a share")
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
	iconType, iconValue := existing.IconType, existing.IconValue
	if request.IconType != nil {
		iconType = *request.IconType
	}
	if request.IconValue != nil {
		iconValue = *request.IconValue
	}
	coverType, coverValue := existing.CoverType, existing.CoverValue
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
	if _, err := s.db.ExecContext(r.Context(), `UPDATE pages SET title = ?, content = ?, content_text = ?, icon_type = ?, icon_value = ?, cover_type = ?, cover_value = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND deleted_at IS NULL`, title, string(content), extractText(string(content)), iconType, iconValue, coverType, coverValue, pageID); err != nil {
		writeError(w, http.StatusInternalServerError, "could not update shared page")
		return
	}
	updated, err := s.loadPage(r.Context(), pageID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not update shared page")
		return
	}
	if updated.ID == item.PageID {
		updated.ParentID = nil
	}
	s.info("shared page updated", "page_id", pageID, "title", updated.Title)
	writeJSON(w, http.StatusOK, updated)
}

func (s *server) publicShareCreate(w http.ResponseWriter, r *http.Request) {
	item, err := s.getShare(r.Context(), r.PathValue("token"))
	if err != nil {
		writeError(w, http.StatusNotFound, "share not found")
		return
	}
	if item.Permission != "write" {
		writeError(w, http.StatusForbidden, "read-only share")
		return
	}
	if !item.TargetIsFolder {
		writeError(w, http.StatusBadRequest, "children can only be created in a shared folder")
		return
	}
	var request shareCreateRequest
	if !readJSON(w, r, &request) {
		return
	}
	parentID := item.PageID
	if request.ParentID != nil {
		parentID = *request.ParentID
	}
	allowed, err := s.sharedPageAllowed(r.Context(), item, parentID)
	if err != nil || !allowed {
		writeError(w, http.StatusNotFound, "parent page not found")
		return
	}
	var parentIsFolder int
	if err := s.db.QueryRowContext(r.Context(), "SELECT is_folder FROM pages WHERE id = ? AND deleted_at IS NULL", parentID).Scan(&parentIsFolder); err != nil || parentIsFolder == 0 {
		writeError(w, http.StatusBadRequest, "parent must be a shared folder")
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
	contentText := ""
	if !request.IsFolder {
		contentText = extractText(string(content))
	}
	isFolder := 0
	if request.IsFolder {
		isFolder = 1
	}
	result, err := s.db.ExecContext(r.Context(), `INSERT INTO pages(parent_id, title, content, content_text, is_folder, icon_type, icon_value, cover_type, cover_value)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, parentID, title, string(content), contentText, isFolder, request.IconType, request.IconValue, request.CoverType, request.CoverValue)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create shared page")
		return
	}
	id, err := result.LastInsertId()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create shared page")
		return
	}
	created, err := s.loadPage(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create shared page")
		return
	}
	s.info("shared page created", "page_id", id, "parent_id", parentID, "title", created.Title, "is_folder", created.IsFolder)
	writeJSON(w, http.StatusCreated, created)
}
