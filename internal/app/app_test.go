package app_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"shortener/internal/app"
	"shortener/internal/auth"
	"shortener/internal/storage"
)

func setup() *app.App {
	return app.New(storage.New(), "http://localhost:8080")
}

func TestShortenAndRedirect(t *testing.T) {
	a := setup()
	body := `{"url":"https://example.com/some/long/path"}`
	req := httptest.NewRequest(http.MethodPost, "/api/shorten", strings.NewReader(body))
	w := httptest.NewRecorder()
	a.HandleShorten(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("shorten: expected 200, got %d", w.Code)
	}
	var resp struct {
		Result string `json:"result"`
	}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(resp.Result, "http://localhost:8080/") {
		t.Fatalf("unexpected result: %q", resp.Result)
	}
	shortID := strings.TrimPrefix(resp.Result, "http://localhost:8080/")

	req2 := httptest.NewRequest(http.MethodGet, "/"+shortID, nil)
	w2 := httptest.NewRecorder()
	a.HandleRedirect(w2, req2)
	if w2.Code != http.StatusTemporaryRedirect {
		t.Fatalf("redirect: expected 307, got %d", w2.Code)
	}
	if loc := w2.Header().Get("Location"); loc != "https://example.com/some/long/path" {
		t.Fatalf("unexpected Location: %q", loc)
	}
}

func TestRedirectNotFound(t *testing.T) {
	a := setup()
	req := httptest.NewRequest(http.MethodGet, "/does-not-exist", nil)
	w := httptest.NewRecorder()
	a.HandleRedirect(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestShortenSetsCookieForNewUser(t *testing.T) {
	a := setup()
	req := httptest.NewRequest(http.MethodPost, "/api/shorten", strings.NewReader(`{"url":"https://example.com"}`))
	w := httptest.NewRecorder()
	a.HandleShorten(w, req)

	cookies := w.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected a cookie to be set")
	}
	if cookies[0].Name != auth.CookieName {
		t.Fatalf("unexpected cookie name: %q", cookies[0].Name)
	}
	userID, sig, ok := auth.ParseCookieValue(cookies[0].Value)
	if !ok || !auth.VerifySignature(userID, sig) {
		t.Fatal("cookie must be signed and verifiable")
	}
}

func TestCookieSignatureVerification(t *testing.T) {
	good := auth.BuildCookieValue("user-1")
	userID, sig, ok := auth.ParseCookieValue(good)
	if !ok || !auth.VerifySignature(userID, sig) {
		t.Fatal("valid cookie must verify")
	}
	if auth.VerifySignature("user-1", "deadbeef") {
		t.Fatal("tampered signature must not verify")
	}
	if _, _, ok := auth.ParseCookieValue("no-separator"); ok {
		t.Fatal("malformed cookie must not parse")
	}
	if _, _, ok := auth.ParseCookieValue(":sig"); ok {
		t.Fatal("empty user ID must not parse")
	}
}

func TestUserURLsReturnsOnlyCurrentUser(t *testing.T) {
	a := setup()

	reqA := httptest.NewRequest(http.MethodPost, "/api/shorten", strings.NewReader(`{"url":"https://example.com/a1"}`))
	wA := httptest.NewRecorder()
	a.HandleShorten(wA, reqA)
	cookieA := wA.Result().Cookies()[0]

	reqA2 := httptest.NewRequest(http.MethodPost, "/api/shorten", strings.NewReader(`{"url":"https://example.com/a2"}`))
	reqA2.AddCookie(cookieA)
	wA2 := httptest.NewRecorder()
	a.HandleShorten(wA2, reqA2)

	reqB := httptest.NewRequest(http.MethodPost, "/api/shorten", strings.NewReader(`{"url":"https://example.com/b1"}`))
	wB := httptest.NewRecorder()
	a.HandleShorten(wB, reqB)

	reqList := httptest.NewRequest(http.MethodGet, "/api/user/urls", nil)
	reqList.AddCookie(cookieA)
	wList := httptest.NewRecorder()
	a.HandleUserURLs(wList, reqList)

	if wList.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", wList.Code)
	}
	var urls []storage.UserURL
	if err := json.NewDecoder(wList.Body).Decode(&urls); err != nil {
		t.Fatal(err)
	}
	if len(urls) != 2 {
		t.Fatalf("expected 2 urls for A, got %d", len(urls))
	}
	for _, u := range urls {
		if u.OriginalURL == "https://example.com/b1" {
			t.Fatal("A must not see B's URLs")
		}
	}
}

func TestUserURLsNoContentForNewUser(t *testing.T) {
	a := setup()
	req := httptest.NewRequest(http.MethodGet, "/api/user/urls", nil)
	w := httptest.NewRecorder()
	a.HandleUserURLs(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", w.Code)
	}
	if len(w.Result().Cookies()) == 0 {
		t.Fatal("expected a new cookie to be issued")
	}
}

func TestUserURLsUnauthorizedForMalformedCookie(t *testing.T) {
	a := setup()
	req := httptest.NewRequest(http.MethodGet, "/api/user/urls", nil)
	req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: "no-separator"})
	w := httptest.NewRecorder()
	a.HandleUserURLs(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestUserURLsIssuesNewCookieOnBadSignature(t *testing.T) {
	a := setup()
	req := httptest.NewRequest(http.MethodGet, "/api/user/urls", nil)
	req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: "user-1:deadbeef"})
	w := httptest.NewRecorder()
	a.HandleUserURLs(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", w.Code)
	}
	if len(w.Result().Cookies()) == 0 {
		t.Fatal("expected a replacement cookie")
	}
}
