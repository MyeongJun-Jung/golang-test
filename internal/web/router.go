package web

import (
	"net/http"
	"path/filepath"

	"github.com/go-chi/chi/v5"

	userapi "go-exam/internal/web/api/v1/user"
	workapi "go-exam/internal/web/api/v1/work"
)

func NewRouter(
	userCtrl *userapi.Controller,
	workCtrl *workapi.Controller,
	wsHandler http.Handler,
) *chi.Mux {
	r := chi.NewRouter()

	r.Route("/api/v1", func(r chi.Router) {
		r.Mount("/user", userapi.Routes(userCtrl))
		r.Mount("/work", workapi.Routes(workCtrl))
	})

	r.Mount("/ws", wsHandler)

	// ------------------------------
	// Svelte Static Files
	// ------------------------------
	staticDir := "./web/dist" // ← svelte build 결과물 위치
	fs := http.FileServer(http.Dir(staticDir))

	// 정적 파일만 직접 서비스
	r.Handle("/assets/*", fs)
	r.Handle("/favicon.ico", fs)
	r.Handle("/manifest.json", fs)

	// SPA fallback 처리
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		indexPath := filepath.Join(staticDir, "index.html")
		http.ServeFile(w, r, indexPath)
	})

	return r
}
