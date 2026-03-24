package http

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"go.uber.org/zap"

	"choice/internal/http/handler"
)

// Server оборачивает стандартный http.Server.
type Server struct {
	httpServer *http.Server
}

// NewServer создаёт HTTP-сервер с маршрутизатором и хранилищами продуктов, комментариев и фотографий.
func NewServer(addr string, productStore handler.ProductStore, commentStore handler.CommentStore, photoStore handler.PhotoStore, logger *zap.Logger) *Server {
	h := newRouter(productStore, commentStore, photoStore, logger)

	var once sync.Once

	s := &http.Server{
		Addr:         addr,
		Handler:      h,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  60 * time.Second,
		ConnState: func(c net.Conn, s http.ConnState) {
			// Выполнится при первом же подключении к серверу
			once.Do(func() {
				var addr net.Addr
				// addr = c.LocalAddr()
				addr = c.RemoteAddr()
				fmt.Printf("Реальный адрес сервера: %s\n", addr)
				logger.Info("HTTP server listening", zap.String("addr", addr.String()))
			})
		},
	}

	return &Server{httpServer: s}
}

// Start запускает HTTP-сервер.
func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

// Shutdown выполняет graceful-остановку сервера.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}
