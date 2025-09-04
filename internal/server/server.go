/*
 * KF2 Admin - HTTP Server
 *
 * Copyright (C) 2024 kilimiao
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <https://www.gnu.org/licenses/>.
 */

package server

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"time"

	"kf2-admin/internal/config"
	"kf2-admin/internal/kf2"
	"kf2-admin/internal/store"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httplog/v2"
)

// Server HTTP 服务器
type Server struct {
	config *config.Config
	store  *store.Store
	kf2    *kf2.Manager
	router *chi.Mux
	server *http.Server
}

// New 创建新的服务器实例
func New(cfg *config.Config, store *store.Store) *Server {
	s := &Server{
		config: cfg,
		store:  store,
		kf2: kf2.NewManager(&kf2.Config{
			InstallPath: cfg.KF2.InstallPath,
			MapsPath:    cfg.KF2.MapsPath,
			ConfigPath:  cfg.KF2.ConfigPath,
			Executable:  cfg.KF2.Executable,
			DefaultPort: cfg.KF2.DefaultPort,
		}),
	}

	s.setupRouter()
	return s
}

// setupRouter 设置路由
func (s *Server) setupRouter() {
	s.router = chi.NewRouter()

	// 中间件
	logger := httplog.NewLogger("kf2-admin", httplog.Options{
		JSON:    false,
		Concise: true,
	})
	s.router.Use(httplog.RequestLogger(logger))
	s.router.Use(middleware.Recoverer)
	s.router.Use(middleware.Timeout(30 * time.Second))

	// 静态文件
	s.router.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	// 路由组
	s.router.Group(func(r chi.Router) {
		r.Use(s.basicAuth)

		// 页面路由
		r.Get("/", s.handleIndex)

		// API 路由
		r.Route("/api", func(r chi.Router) {
			r.Get("/status", s.handleGetStatus)
			r.Post("/start", s.handleStartServer)
			r.Post("/stop", s.handleStopServer)
			r.Get("/maps", s.handleGetMaps)
		})
	})
}

// basicAuth 基本认证中间件
func (s *Server) basicAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		username, password, ok := r.BasicAuth()
		if !ok || username != s.config.Auth.Username || password != s.config.Auth.Password {
			w.Header().Set("WWW-Authenticate", `Basic realm="KF2 Admin"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// handleIndex 处理首页
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("web/templates/index.html")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	data := map[string]any{
		"title": "KF2 Admin",
	}

	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

// handleGetStatus 获取服务器状态
func (s *Server) handleGetStatus(w http.ResponseWriter, r *http.Request) {
	status := s.kf2.GetStatus()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"success": true,
		"data":    status,
	})
}

// handleStartServer 启动服务器
func (s *Server) handleStartServer(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	params := make(map[string]any)

	// 解析表单参数
	if mapName := r.FormValue("map"); mapName != "" {
		params["map"] = mapName
	}
	if portStr := r.FormValue("port"); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil {
			params["port"] = port
		}
	}
	if maxPlayersStr := r.FormValue("max_players"); maxPlayersStr != "" {
		if maxPlayers, err := strconv.Atoi(maxPlayersStr); err == nil {
			params["max_players"] = maxPlayers
		}
	}
	if maxMonstersStr := r.FormValue("max_monsters"); maxMonstersStr != "" {
		if maxMonsters, err := strconv.Atoi(maxMonstersStr); err == nil {
			params["max_monsters"] = maxMonsters
		}
	}

	// 启动服务器
	if err := s.kf2.StartServer(params); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	// 记录审计日志
	detail := fmt.Sprintf("params: %v", params)
	s.store.CreateAudit("admin", "start_server", &detail)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"success": true,
		"message": "Server started successfully",
	})
}

// handleStopServer 停止服务器
func (s *Server) handleStopServer(w http.ResponseWriter, r *http.Request) {
	if err := s.kf2.StopServer(); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	// 记录审计日志
	s.store.CreateAudit("admin", "stop_server", nil)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"success": true,
		"message": "Server stopped successfully",
	})
}

// handleGetMaps 获取地图列表
func (s *Server) handleGetMaps(w http.ResponseWriter, r *http.Request) {
	maps, err := s.store.GetMapsInCycle()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]any{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"success": true,
		"data":    maps,
	})
}

// ListenAndServe 启动服务器
func (s *Server) ListenAndServe(addr string) error {
	s.server = &http.Server{
		Addr:         addr,
		Handler:      s.router,
		ReadTimeout:  time.Duration(s.config.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(s.config.Server.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(s.config.Server.IdleTimeout) * time.Second,
	}

	return s.server.ListenAndServe()
}

// Shutdown 优雅关闭服务器
func (s *Server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
