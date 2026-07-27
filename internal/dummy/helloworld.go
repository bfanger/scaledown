package dummy

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
)

type HelloWorld struct {
	httpServer *http.Server
}

func NewHelloWorld() *HelloWorld {
	return &HelloWorld{}
}

const port = ":7777"

func (s *HelloWorld) Start(_ context.Context) (string, error) {
	s.httpServer = &http.Server{
		Addr: port,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			if _, err := w.Write([]byte("hello world")); err != nil {
				slog.Error("failed to write response", "error", err)
			}
		}),
	}
	l, err := net.Listen("tcp", port)
	if err != nil {
		return "", fmt.Errorf("failed to listen: %w", err)
	}
	go func() {
		if err := s.httpServer.Serve(l); err != nil {
			slog.Error("http server error", "error", err)
		}
	}()
	return port, nil
}

func (s *HelloWorld) Stop(ctx context.Context) error {
	err := s.httpServer.Shutdown(ctx)
	s.httpServer = nil
	return err
}
