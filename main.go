package main

import (
	"bookmarkapi/handler"
	"bookmarkapi/middleware"
	"bookmarkapi/store"
	"fmt"
	"net/http"
)

const PORT = 8080

func main() {
	s := store.NewMemoryStore()
	h := handler.NewBookmarkHandler(s)

	mux := http.NewServeMux()

	// Route 1: /bookmarks — GET (GetAll) aur POST (CreateBookmark)
	mux.HandleFunc("/bookmarks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.GetAll(w, r)
		case http.MethodPost:
			h.CreateBookmark(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Route 2: /bookmarks/ — GET (GetById) aur DELETE (Delete)
	mux.HandleFunc("/bookmarks/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.GetById(w, r)
		case http.MethodDelete:
			h.Delete(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Route 3: /bookmarks/search — GET (Search)
	mux.HandleFunc("/bookmarks/search", func(w http.ResponseWriter, r *http.Request) {
		h.Search(w, r)
	})

	loggedMux := middleware.Logger(mux)

	fmt.Printf("BookmarkAPI starting on :%d\n", PORT)
	http.ListenAndServe(":8080", loggedMux)
}
