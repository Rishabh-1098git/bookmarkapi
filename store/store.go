package store

import (
	"bookmarkapi/model"
	"strings"
	"sync"
)

type Store interface {
	Add(bookmark model.Bookmark)
	GetAll() []model.Bookmark
	GetById(id string) (model.Bookmark, bool)
	Delete(id string) bool
	Search(query string) []model.Bookmark
}

type MemoryStore struct {
	bookmarks map[string]model.Bookmark
	mutex     sync.RWMutex
}

func (m *MemoryStore) Add(bookmark model.Bookmark) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.bookmarks[bookmark.ID] = bookmark

}
func (m *MemoryStore) Delete(id string) bool {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	_, ok := m.bookmarks[id] // ok = true if key exists
	if ok {
		delete(m.bookmarks, id)
	}
	return ok
}

func (m *MemoryStore) GetAll() []model.Bookmark {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	result := make([]model.Bookmark, 0)

	for _, bookmark := range m.bookmarks {
		result = append(result, bookmark)
	}
	return result
}

func (m *MemoryStore) GetById(id string) (model.Bookmark, bool) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	bookmark, ok := m.bookmarks[id]
	return bookmark, ok
}

func (m *MemoryStore) Search(query string) []model.Bookmark {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	result := make([]model.Bookmark, 0)
	for _, bookmark := range m.bookmarks {
		if strings.Contains(strings.ToLower(bookmark.Title), strings.ToLower(query)) ||
			strings.Contains(strings.ToLower(bookmark.URL), strings.ToLower(query)) {
			result = append(result, bookmark)
		}
	}

	return result
}
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		bookmarks: make(map[string]model.Bookmark),
	}
}
