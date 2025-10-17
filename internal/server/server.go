package server

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/DaniilPodruchnyi/Multiagent-Analysis-System-Backend/internal/handlers"
)

type Server struct {
	httpServer *http.Server
	mux        *http.ServeMux
}

func NewServer(addr string, messageHandler *handlers.MessageHandler) *Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/message", messageHandler.HandleMessage)

	// Health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	return &Server{
		httpServer: &http.Server{
			Addr:         addr,
			Handler:      mux,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
		mux: mux,
	}
}

func (s *Server) Start() error {
	log.Printf("HTTP сервер слушает на %s", s.httpServer.Addr)
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.httpServer.Shutdown(ctx)
}
