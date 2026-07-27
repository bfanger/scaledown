package service

import (
	"context"
	"net"
	"net/http"

	"github.com/pkg/errors"
)

type DummyService struct {
	httpServer *http.Server
}

func NewDummyService() *DummyService {
	return &DummyService{}
}

const dummyPort = ":7777"

func (d *DummyService) Start(ctx context.Context) (string, error) {
	d.httpServer = &http.Server{
		Addr: dummyPort,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("hello world"))
		}),
	}
	l, err := net.Listen("tcp", dummyPort)
	if err != nil {
		return "", errors.Wrap(err, "failed to listen")
	}
	go func() {
		d.httpServer.Serve(l)
	}()
	return ":7777", nil
}

func (d *DummyService) Stop(ctx context.Context) error {
	err := d.httpServer.Shutdown(ctx)
	d.httpServer = nil
	return err
}
