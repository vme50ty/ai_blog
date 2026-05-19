package handler

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"

	"blog/app"
	"blog/domain"
)

type HTTPHandler struct {
	app           *app.BlogApp
	frontendFS    fs.FS
	frontendFiles http.Handler
}

type updateProfileRequest struct {
	Name      string `json:"name"`
	Bio       string `json:"bio"`
	AvatarURL string `json:"avatar_url"`
}

type createPostRequest struct {
	Title        string   `json:"title"`
	Summary      string   `json:"summary"`
	Markdown     string   `json:"markdown"`
	Tags         []string `json:"tags"`
	PushToGitHub bool     `json:"push_to_github"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func NewRouter(blogApp *app.BlogApp, frontendDir string) http.Handler {
	frontendFS := os.DirFS(frontendDir)
	handler := &HTTPHandler{
		app:           blogApp,
		frontendFS:    frontendFS,
		frontendFiles: http.FileServer(http.FS(frontendFS)),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handler.handleHealth)
	mux.HandleFunc("/api/site", handler.handleSite)
	mux.HandleFunc("/api/profile", handler.handleProfile)
	mux.HandleFunc("/api/posts", handler.handlePosts)
	mux.HandleFunc("/api/posts/", handler.handlePost)
	mux.HandleFunc("/", handler.handleFrontend)
	return requestLogger(mux)
}

func (h *HTTPHandler) handleFrontend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	cleanedPath := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if cleanedPath == "" || !strings.Contains(path.Base(cleanedPath), ".") {
		h.serveFrontendIndex(w, r)
		return
	}

	if !fs.ValidPath(cleanedPath) {
		writeError(w, http.StatusNotFound, "route not found")
		return
	}

	file, err := h.frontendFS.Open(cleanedPath)
	if err != nil {
		writeError(w, http.StatusNotFound, "route not found")
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil || info.IsDir() {
		writeError(w, http.StatusNotFound, "route not found")
		return
	}

	cloned := r.Clone(r.Context())
	cloned.URL = cloneURL(r.URL)
	cloned.URL.Path = "/" + cleanedPath
	h.frontendFiles.ServeHTTP(w, cloned)
}

func (h *HTTPHandler) serveFrontendIndex(w http.ResponseWriter, r *http.Request) {
	page, err := fs.ReadFile(h.frontendFS, "index.html")
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "frontend build not found")
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}
	if _, err := w.Write(page); err != nil {
		log.Printf("write frontend entry error: %v", err)
	}
}

func (h *HTTPHandler) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": map[string]string{"status": "ok"},
	})
}

func (h *HTTPHandler) handleSite(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	site, err := h.app.GetSite(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"data": site})
}

func (h *HTTPHandler) handleProfile(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		profile, err := h.app.GetProfile(r.Context())
		if err != nil {
			writeDomainError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"data": profile})
	case http.MethodPut:
		defer r.Body.Close()

		request := updateProfileRequest{}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&request); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		profile, err := h.app.UpdateProfile(r.Context(), app.UpdateProfileCommand{
			Name:      request.Name,
			Bio:       request.Bio,
			AvatarURL: request.AvatarURL,
		})
		if err != nil {
			writeDomainError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{"data": profile})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *HTTPHandler) handlePosts(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		posts, source, err := h.app.ListPosts(r.Context())
		if err != nil {
			writeDomainError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"data": map[string]any{
				"posts":  posts,
				"source": source,
			},
		})
	case http.MethodPost:
		defer r.Body.Close()

		request := createPostRequest{}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&request); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		result, err := h.app.CreatePost(r.Context(), app.CreatePostCommand{
			Title:        request.Title,
			Summary:      request.Summary,
			Markdown:     request.Markdown,
			Tags:         request.Tags,
			PushToGitHub: request.PushToGitHub,
		})
		if err != nil {
			writeDomainError(w, err)
			return
		}

		writeJSON(w, http.StatusCreated, map[string]any{"data": result})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *HTTPHandler) handlePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	slug := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/posts/"), "/")
	if slug == "" {
		writeError(w, http.StatusNotFound, "route not found")
		return
	}

	post, err := h.app.GetPost(r.Context(), slug)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": post})
}

func writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidTitle), errors.Is(err, domain.ErrInvalidMarkdown):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrPostNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, errorResponse{Error: message})
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("write response error: %v", err)
	}
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func cloneURL(source *url.URL) *url.URL {
	cloned := *source
	return &cloned
}
