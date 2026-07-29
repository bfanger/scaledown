package dummy

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync/atomic"
)

type HelloWorld struct {
	httpServer atomic.Pointer[http.Server]
	port       string
}

func NewHelloWorld(port string) *HelloWorld {
	return &HelloWorld{port: port}
}

func (s *HelloWorld) Start(_ context.Context) (string, error) {
	server := &http.Server{
		Addr: s.port,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			if _, err := w.Write([]byte("hello world")); err != nil {
				slog.Error("failed to write response", "error", err)
			}
		}),
	}
	s.httpServer.Store(server)
	l, err := net.Listen("tcp", s.port)
	if err != nil {
		return "", fmt.Errorf("failed to listen: %w", err)
	}
	go func() {
		srv := s.httpServer.Load()
		if srv == nil {
			slog.Error("service was stopped, before it started")
			return
		}
		if err := srv.Serve(l); err != nil {
			slog.Error("http server error", "error", err)
		}
	}()
	return s.port, nil
}

func (s *HelloWorld) Stop(ctx context.Context) error {
	srv := s.httpServer.Load()
	s.httpServer.Store(nil)
	if srv != nil {
		return srv.Shutdown(ctx)
	}
	return nil
}
