package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const sessionCookieName = "nota_session"

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/auth/login", s.login)
	mux.HandleFunc("POST /api/auth/logout", s.logout)
	mux.HandleFunc("GET /api/auth/me", s.withAuth(s.me))
	mux.HandleFunc("GET /api/pages", s.withAuth(s.listPages))
	mux.HandleFunc("POST /api/pages", s.withAuth(s.createPage))
	mux.HandleFunc("POST /api/pages/{id}/copy", s.withAuth(s.copyPage))
	mux.HandleFunc("POST /api/pages/{id}/share", s.withAuth(s.createShare))
	mux.HandleFunc("GET /api/pages/{id}/shares", s.withAuth(s.listShares))
	mux.HandleFunc("DELETE /api/shares/{token}", s.withAuth(s.revokeShare))
	mux.HandleFunc("GET /api/public/shares/{token}", s.publicShare)
	mux.HandleFunc("GET /api/public/shares/{token}/pages/{id}", s.publicSharePage)
	mux.HandleFunc("PATCH /api/public/shares/{token}/pages/{id}", s.publicShareUpdate)
	mux.HandleFunc("POST /api/public/shares/{token}/pages", s.publicShareCreate)
	mux.HandleFunc("GET /api/pages/{id}/export", s.withAuth(s.exportPage))
	mux.HandleFunc("GET /api/pages/{id}", s.withAuth(s.getPage))
	mux.HandleFunc("PATCH /api/pages/{id}", s.withAuth(s.updatePage))
	mux.HandleFunc("DELETE /api/pages/{id}", s.withAuth(s.deletePage))
	mux.HandleFunc("GET /api/trash", s.withAuth(s.listTrashedPages))
	mux.HandleFunc("POST /api/trash/{id}/restore", s.withAuth(s.restorePage))
	mux.HandleFunc("DELETE /api/trash/{id}", s.withAuth(s.permanentlyDeletePage))
	mux.HandleFunc("GET /api/search", s.withAuth(s.searchPages))
	mux.HandleFunc("POST /api/import", s.withAuth(s.importFile))
	mux.HandleFunc("POST /api/assets", s.withAuth(s.uploadAsset))
	mux.HandleFunc("GET /api/assets/{id}", s.withAuth(s.getAsset))
	mux.Handle("/api/", s.withAuth(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "API route not found")
	}))
	mux.Handle("/", spaHandler())
	return securityHeaders(sameOrigin(mux))
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https:; connect-src 'self'; font-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

func sameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost || r.Method == http.MethodPatch || r.Method == http.MethodPut || r.Method == http.MethodDelete {
			if strings.EqualFold(r.Header.Get("Sec-Fetch-Site"), "cross-site") {
				writeError(w, http.StatusForbidden, "cross-site request blocked")
				return
			}
			origin := r.Header.Get("Origin")
			if origin != "" {
				allowedOrigin := strings.TrimRight(os.Getenv("ALLOWED_ORIGIN"), "/")
				if allowedOrigin != "" {
					if origin != allowedOrigin {
						writeError(w, http.StatusForbidden, "origin not allowed")
						return
					}
				} else {
					parsed, err := url.Parse(origin)
					if err != nil || !strings.EqualFold(parsed.Host, r.Host) {
						writeError(w, http.StatusForbidden, "origin not allowed")
						return
					}
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, err := s.currentUser(r); err != nil {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		next.ServeHTTP(w, r)
	}
}

func (s *server) currentUser(r *http.Request) (*user, error) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || cookie.Value == "" {
		return nil, sql.ErrNoRows
	}
	var result user
	err = s.db.QueryRowContext(r.Context(), `SELECT u.id, u.username
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token = ? AND s.expires_at > ?`, cookie.Value, time.Now().Unix()).Scan(&result.ID, &result.Username)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &request) {
		return
	}
	request.Username = strings.TrimSpace(request.Username)
	rateKey := loginRateKey(request.Username, r.RemoteAddr)
	if !s.loginLimiter.allow(rateKey) {
		s.warn("login rate limited", "username", request.Username, "remote_addr", r.RemoteAddr)
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusTooManyRequests, "too many login attempts")
		return
	}
	if request.Username == "" || request.Password == "" {
		writeError(w, http.StatusBadRequest, "username and password are required")
		return
	}

	var stored user
	var passwordHash string
	err := s.db.QueryRowContext(r.Context(), "SELECT id, username, password_hash FROM users WHERE username = ?", request.Username).Scan(&stored.ID, &stored.Username, &passwordHash)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(request.Password)) != nil {
		s.warn("login failed", "username", request.Username, "remote_addr", r.RemoteAddr)
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}

	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create session")
		return
	}
	token := hex.EncodeToString(tokenBytes)
	expiresAt := time.Now().Add(7 * 24 * time.Hour)
	if _, err := s.db.ExecContext(r.Context(), "DELETE FROM sessions WHERE expires_at <= ?", time.Now().Unix()); err != nil {
		writeError(w, http.StatusInternalServerError, "could not clean sessions")
		return
	}
	if _, err := s.db.ExecContext(r.Context(), "INSERT INTO sessions(token, user_id, expires_at) VALUES (?, ?, ?)", token, stored.ID, expiresAt.Unix()); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create session")
		return
	}
	s.loginLimiter.reset(rateKey)
	s.info("user logged in", "user_id", stored.ID, "username", stored.Username, "remote_addr", r.RemoteAddr)
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		MaxAge:   int((7 * 24 * time.Hour).Seconds()),
		HttpOnly: true,
		Secure:   os.Getenv("COOKIE_SECURE") == "true",
		SameSite: http.SameSiteStrictMode,
	})
	writeJSON(w, http.StatusOK, stored)
}

func (s *server) logout(w http.ResponseWriter, r *http.Request) {
	s.info("user logged out", "remote_addr", r.RemoteAddr)
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		_, _ = s.db.ExecContext(r.Context(), "DELETE FROM sessions WHERE token = ?", cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(1, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   os.Getenv("COOKIE_SECURE") == "true",
		SameSite: http.SameSiteStrictMode,
	})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *server) me(w http.ResponseWriter, r *http.Request) {
	current, err := s.currentUser(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	writeJSON(w, http.StatusOK, current)
}
