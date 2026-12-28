package main

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

const maxAssetSize = 10 << 20

var generatedIconValues = map[string]struct{}{
	"geo-circle": {}, "geo-square": {}, "geo-triangle": {}, "geo-diamond": {},
	"geo-hexagon": {}, "geo-arrow": {}, "nature-leaf": {}, "nature-mountain": {},
	"nature-sun": {}, "nature-wave": {}, "tech-code": {}, "tech-cloud": {},
	"tech-shield": {}, "tech-bolt": {}, "abstract-rings": {}, "abstract-grid": {},
}

var galleryCoverValues = map[string]struct{}{
	"gallery-1": {}, "gallery-2": {}, "gallery-3": {},
	"gallery-4": {}, "gallery-5": {}, "gallery-6": {},
}

func validHTTPURL(value string) bool {
	if value == "" || len(value) > 2048 {
		return false
	}
	parsed, err := url.ParseRequestURI(value)
	if err != nil || parsed.Host == "" || parsed.User != nil {
		return false
	}
	return parsed.Scheme == "http" || parsed.Scheme == "https"
}

func validateUploadReference(ctx context.Context, db *sql.DB, kind, value string) error {
	if !strings.HasPrefix(value, "/api/assets/") {
		return errors.New("invalid uploaded asset reference")
	}
	id, err := strconv.ParseInt(strings.TrimPrefix(value, "/api/assets/"), 10, 64)
	if err != nil || id <= 0 {
		return errors.New("invalid uploaded asset reference")
	}
	var exists int
	err = db.QueryRowContext(ctx, "SELECT 1 FROM assets WHERE id = ? AND kind = ?", id, kind).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("uploaded asset not found")
	}
	return err
}

func validateIcon(ctx context.Context, db *sql.DB, iconType, iconValue string) error {
	switch iconType {
	case "none":
		if iconValue != "" {
			return errors.New("icon value must be empty for none")
		}
	case "emoji":
		if utf8.RuneCountInString(iconValue) == 0 || utf8.RuneCountInString(iconValue) > 16 {
			return errors.New("invalid emoji")
		}
	case "generated":
		if _, ok := generatedIconValues[iconValue]; !ok {
			return errors.New("unknown generated icon")
		}
	case "upload":
		return validateUploadReference(ctx, db, "icon", iconValue)
	case "url":
		if !validHTTPURL(iconValue) {
			return errors.New("invalid icon URL")
		}
	default:
		return errors.New("unknown icon type")
	}
	return nil
}

func validateCover(ctx context.Context, db *sql.DB, coverType, coverValue string) error {
	switch coverType {
	case "none":
		if coverValue != "" {
			return errors.New("cover value must be empty for none")
		}
	case "gallery":
		if _, ok := galleryCoverValues[coverValue]; !ok {
			return errors.New("unknown gallery cover")
		}
	case "upload":
		return validateUploadReference(ctx, db, "cover", coverValue)
	case "url":
		if !validHTTPURL(coverValue) {
			return errors.New("invalid cover URL")
		}
	default:
		return errors.New("unknown cover type")
	}
	return nil
}

func validateFolderAssets(ctx context.Context, db *sql.DB, isFolder bool, iconType, iconValue, coverType, coverValue string) error {
	if !isFolder {
		if iconType != "none" && iconType != "" || iconValue != "" || coverType != "none" && coverType != "" || coverValue != "" {
			return errors.New("icons and covers are only available for folders")
		}
		return nil
	}
	if err := validateIcon(ctx, db, iconType, iconValue); err != nil {
		return err
	}
	return validateCover(ctx, db, coverType, coverValue)
}

func (s *server) uploadAsset(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAssetSize+(1<<20))
	if err := r.ParseMultipartForm(2 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "invalid multipart upload")
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	kind := r.FormValue("kind")
	if kind != "icon" && kind != "cover" {
		writeError(w, http.StatusBadRequest, "kind must be icon or cover")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "image file is required")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxAssetSize+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "could not read image")
		return
	}
	if len(data) == 0 || len(data) > maxAssetSize {
		writeError(w, http.StatusBadRequest, "image exceeds the 10 MB limit")
		return
	}
	mimeType := http.DetectContentType(data)
	switch mimeType {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
	default:
		writeError(w, http.StatusBadRequest, "only JPEG, PNG, WebP and GIF images are allowed")
		return
	}
	filename := filepath.Base(header.Filename)
	if filename == "" || filename == "." {
		filename = "upload"
	}
	result, err := s.db.ExecContext(r.Context(), "INSERT INTO assets(kind, mime_type, filename, data) VALUES (?, ?, ?, ?)", kind, mimeType, filename, data)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save image")
		return
	}
	id, err := result.LastInsertId()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save image")
		return
	}
	s.info("asset uploaded", "asset_id", id, "kind", kind, "mime_type", mimeType)
	writeJSON(w, http.StatusCreated, map[string]any{
		"id": id, "url": "/api/assets/" + strconv.FormatInt(id, 10), "mime_type": mimeType,
	})
}

func (s *server) getAsset(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid asset id")
		return
	}
	var mimeType string
	var data []byte
	err = s.db.QueryRowContext(r.Context(), "SELECT mime_type, data FROM assets WHERE id = ?", id).Scan(&mimeType, &data)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "asset not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load image")
		return
	}
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
