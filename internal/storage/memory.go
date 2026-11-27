package storage

import "sync"

// UserURL — одна сокращённая ссылка пользователя.
type UserURL struct {
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

// Storage — потокобезопасное in-memory хранилище.
type Storage struct {
	mu       sync.RWMutex
	urls     map[string]string    // shortID -> originalURL
	userURLs map[string][]UserURL // userID  -> список его ссылок
}

func New() *Storage {
	return &Storage{
		urls:     make(map[string]string),
		userURLs: make(map[string][]UserURL),
	}
}

// Save сохраняет связь shortID -> originalURL и привязывает её к userID.
func (s *Storage) Save(shortID, originalURL, userID, shortURL string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.urls[shortID] = originalURL
	s.userURLs[userID] = append(s.userURLs[userID], UserURL{
		ShortURL:    shortURL,
		OriginalURL: originalURL,
	})
}

// Get возвращает оригинальный URL по короткому идентификатору.
func (s *Storage) Get(shortID string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	url, ok := s.urls[shortID]
	return url, ok
}

// GetUserURLs возвращает копию списка ссылок пользователя.
func (s *Storage) GetUserURLs(userID string) []UserURL {
	s.mu.RLock()
	defer s.mu.RUnlock()
	urls := s.userURLs[userID]
	if urls == nil {
		return nil
	}
	out := make([]UserURL, len(urls))
	copy(out, urls)
	return out
}
