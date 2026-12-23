package httpserver

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func Start(addr, port, path string, h http.HandlerFunc) *http.Server {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Get(path, h)
	s := http.Server{Handler: r, Addr: net.JoinHostPort(addr, port), ReadTimeout: 20 * time.Second, WriteTimeout: 20 * time.Second}
	go func() {
		err := s.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Printf("error start server")
		}
	}()
	fmt.Println("server started")
	return &s
}

func Close(s *http.Server) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := s.Shutdown(ctx)
	if err != nil {
		fmt.Println("error close server")
	}
	fmt.Println("server closed")
}
