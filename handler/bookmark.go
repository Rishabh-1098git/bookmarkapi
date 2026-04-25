package handler

import (
	"bookmarkapi/model"
	"bookmarkapi/store"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

type BookmarkHandler struct {
	store store.Store
}

func NewBookmarkHandler(s store.Store) *BookmarkHandler {
	return &BookmarkHandler{store: s}
}

func generateID() string {
	return fmt.Sprintf("%d", rand.Int63())
}

func (h *BookmarkHandler) CreateBookmark(w http.ResponseWriter, r *http.Request) {
	var bookmark model.Bookmark
	err := json.NewDecoder(r.Body).Decode(&bookmark)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	bookmark.ID = generateID()
	bookmark.CreatedAt = time.Now()

	h.store.Add(bookmark)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(bookmark)
}

func (h *BookmarkHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(h.store.GetAll())
}

func (h *BookmarkHandler) GetById(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(r.URL.Path, "/")
	id := parts[len(parts)-1]

	bookmark, ok := h.store.GetById(id)

	if !ok {
		http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
	} else {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(bookmark)
	}
}

//Ab Delete aur Search dono likho — pattern ab tujhe pata hai, hints nahi dunga pehle se. Khud try karo dono. Yaad rakh:
//Delete — id nikalo, store se delete karo, agar nahi mila 404, mila toh 200
//Search — r.URL.Query().Get("q") se query nikalo, store se search karo, JSON bhejo

func (h *BookmarkHandler) Delete(w http.ResponseWriter, r *http.Request) {
	part := strings.Split(r.URL.Path, "/")
	id := part[len(part)-1]

	ok := h.store.Delete(id)
	if !ok {
		http.Error(w, http.StatusText(404), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
}

func (h *BookmarkHandler) Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")

	results := h.store.Search(query)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(results)
}
