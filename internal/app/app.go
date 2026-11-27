package app

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync/atomic"

	"shortener/internal/auth"
	"shortener/internal/storage"
)

type App struct {
	counter atomic.Uint64
	storage *storage.Storage
	baseURL string
}

func New(s *storage.Storage, baseURL string) *App {
	return &App{storage: s, baseURL: baseURL}
}

// ---------- POST /api/shorten ----------

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	Result string `json:"result"`
}

func (a *App) HandleShorten(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := a.resolveOrCreateUser(w, r)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	shortID := a.nextShortID()
	shortURL := a.baseURL + "/" + shortID
	a.storage.Save(shortID, req.URL, userID, shortURL)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(shortenResponse{Result: shortURL})
}

// ---------- GET /{id} ----------

func (a *App) HandleRedirect(w http.ResponseWriter, r *http.Request) {
	shortID := strings.TrimPrefix(r.URL.Path, "/")
	if shortID == "" || strings.Contains(shortID, "/") {
		http.NotFound(w, r)
		return
	}
	original, ok := a.storage.Get(shortID)
	if !ok {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, original, http.StatusTemporaryRedirect)
}

// ---------- GET /api/user/urls ----------

func (a *App) HandleUserURLs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	cookie, err := r.Cookie(auth.CookieName)
	if err != nil {
		newID, gerr := auth.GenerateUserID()
		if gerr != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		auth.SetUserCookie(w, newID)
		w.WriteHeader(http.StatusNoContent)
		return
	}

	userID, sig, ok := auth.ParseCookieValue(cookie.Value)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	if !auth.VerifySignature(userID, sig) {
		newID, gerr := auth.GenerateUserID()
		if gerr != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		auth.SetUserCookie(w, newID)
		w.WriteHeader(http.StatusNoContent)
		return
	}

	urls := a.storage.GetUserURLs(userID)
	if len(urls) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(urls)
}

// ---------- helpers ----------

func (a *App) resolveOrCreateUser(w http.ResponseWriter, r *http.Request) (string, error) {
	if cookie, err := r.Cookie(auth.CookieName); err == nil {
		if userID, sig, ok := auth.ParseCookieValue(cookie.Value); ok && auth.VerifySignature(userID, sig) {
			return userID, nil
		}
	}
	userID, err := auth.GenerateUserID()
	if err != nil {
		return "", err
	}
	auth.SetUserCookie(w, userID)
	return userID, nil
}

func (a *App) nextShortID() string {
	n := a.counter.Add(1)
	return encodeBase62(n)
}

func encodeBase62(n uint64) string {
	const chars = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	if n == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = chars[n%62]
		n /= 62
	}
	return string(buf[i:])
}
