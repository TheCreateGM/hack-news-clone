package server

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"hacknews/backend/internal/cache"
	"hacknews/backend/internal/hn"
)

type Server struct {
	Router    *chi.Mux
	HN        *hn.Client
	ItemCache *cache.TTLCache[int, hn.Item]
	ListCache *cache.TTLCache[string, []int]
	StaticDir string
}

func New() *Server {
	corsOrigins := os.Getenv("CORS_ALLOW_ORIGINS")
	if corsOrigins == "" {
		corsOrigins = "*"
	}
	cacheDisabled := strings.ToLower(os.Getenv("CACHE_DISABLED")) == "true"
	apiBase := os.Getenv("HN_API_BASE_URL")

	// Resolve static directory for serving the built frontend
	staticDir := os.Getenv("FRONTEND_DIR")
	if staticDir == "" {
		// Default to ../frontend/dist relative to backend working dir
		cwd, _ := os.Getwd()
		staticDir = filepath.Clean(filepath.Join(cwd, "../frontend/dist"))
	}
	log.Printf("static: serving frontend from %s", staticDir)

	s := &Server{
		Router:    chi.NewRouter(),
		HN:        hn.NewClient(apiBase),
		ItemCache: cache.NewTTLCache[int, hn.Item](3*time.Minute, !cacheDisabled),
		ListCache: cache.NewTTLCache[string, []int](1*time.Minute, !cacheDisabled),
		StaticDir: staticDir,
	}

	s.Router.Use(middleware.RequestID)
	s.Router.Use(middleware.RealIP)
	s.Router.Use(middleware.Logger)
	s.Router.Use(middleware.Recoverer)
	// Apply reasonable per-request timeout and gzip compression
	s.Router.Use(middleware.Timeout(30 * time.Second))
	s.Router.Use(middleware.Compress(5, "text/html", "application/json", "text/css", "application/javascript"))
	s.Router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{corsOrigins},
		AllowedMethods:   []string{"GET", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	s.Router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	s.Router.Route("/api", func(r chi.Router) {
		r.Get("/topstories", s.handleStories("topstories"))
		r.Get("/newstories", s.handleStories("newstories"))
		r.Get("/beststories", s.handleStories("beststories"))
		r.Get("/askstories", s.handleStories("askstories"))
		r.Get("/showstories", s.handleStories("showstories"))
		r.Get("/jobstories", s.handleStories("jobstories"))

		r.Get("/item/{id}", s.handleItem())
		r.Get("/user/{id}", s.handleUser())
		r.Get("/updates", s.handleUpdates())
	})

	// Static frontend with SPA fallback
	s.mountStatic()

	return s
}

func (s *Server) mountStatic() {
	fileServer := http.FileServer(http.Dir(s.StaticDir))

	// Serve assets under /assets (vite default) directly with long cache
	s.Router.Group(func(r chi.Router) {
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				next.ServeHTTP(w, r)
			})
		})
		r.Handle("/assets/*", fileServer)
	})

	// Root and any non-API GET path should serve index.html (SPA fallback) when file does not exist
	s.Router.Get("/*", func(w http.ResponseWriter, r *http.Request) {
		// Avoid intercepting API and healthz
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/healthz" {
			http.NotFound(w, r)
			return
		}

		// Try to serve the exact file if it exists
		requested := filepath.Clean(filepath.Join(s.StaticDir, strings.TrimPrefix(r.URL.Path, "/")))
		if fi, err := os.Stat(requested); err == nil && !fi.IsDir() {
			w.Header().Set("Cache-Control", "public, max-age=600")
			http.ServeFile(w, r, requested)
			return
		}
		// Fallback to index.html
		indexPath := filepath.Join(s.StaticDir, "index.html")
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, indexPath)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func parsePageLimit(r *http.Request) (int, int) {
	page := 1
	limit := 30
	if v := r.URL.Query().Get("page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			page = n
		}
	}
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	return page, limit
}

func (s *Server) handleStories(list string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, limit := parsePageLimit(r)
		cacheKey := list

		ids, ok := s.ListCache.Get(cacheKey)
		if !ok {
			var err error
			ids, err = s.HN.GetIDs(r.Context(), list)
			if err != nil {
				writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
				return
			}
			s.ListCache.Set(cacheKey, ids, false)
		}

		start := (page - 1) * limit
		if start < 0 {
			start = 0
		}
		if start >= len(ids) {
			writeJSON(w, http.StatusOK, map[string]any{"items": []hn.Item{}, "total": len(ids), "page": page, "limit": limit})
			return
		}
		end := start + limit
		if end > len(ids) {
			end = len(ids)
		}
		pageIDs := ids[start:end]

		items := make([]hn.Item, 0, len(pageIDs))
		for _, id := range pageIDs {
			if it, ok := s.ItemCache.Get(id); ok {
				items = append(items, it)
				continue
			}
			it, err := s.HN.GetItem(r.Context(), id)
			if err != nil {
				continue
			}
			s.ItemCache.Set(id, it, false)
			items = append(items, it)
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"items": items,
			"total": len(ids),
			"page":  page,
			"limit": limit,
		})
	}
}

func (s *Server) handleItem() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idStr)
		if err != nil || id <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
			return
		}
		if it, ok := s.ItemCache.Get(id); ok {
			writeJSON(w, http.StatusOK, it)
			return
		}
		it, err := s.HN.GetItem(r.Context(), id)
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		s.ItemCache.Set(id, it, false)
		writeJSON(w, http.StatusOK, it)
	}
}

func (s *Server) handleUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if id == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid user id"})
			return
		}
		user, err := s.HN.GetUser(r.Context(), id)
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, user)
	}
}

func (s *Server) handleUpdates() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := s.HN.GetUpdates(r.Context())
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, u)
	}
}
