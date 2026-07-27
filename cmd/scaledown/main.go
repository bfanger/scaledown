package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bfanger/scaledown/internal/service"
)

var logger *slog.Logger

func main() {
	port := flag.Int("port", 8888, "port to listen on (default: 8888)")
	llmShutdown := flag.Bool("llm-shutdown", false, "Stop after 3s")
	verbose := flag.Bool("v", false, "enable verbose logging")
	timeout := flag.Int("timeout", 300, "idle timeout in seconds (default: 300)")
	start := flag.String("start", "", "command to start the service")
	stop := flag.String("stop", "", "command to stop the service")
	target := flag.String("target", "", "target address to connect to (e.g. localhost:7777)")
	flag.Parse()

	if *verbose {
		logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
		slog.SetDefault(logger)
	}
	scheduler := service.NewScheduler(
		service.NewStartStopService(*start, *stop, *target),
		time.Duration(*timeout)*time.Second,
	)

	ctx := context.Background()
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		slog.Error("failed to listen", "port", *port, "error", err)
		os.Exit(1)
	}
	shutdown := func() {
		slog.Info("shutting down")
		if err := listener.Close(); err != nil {
			slog.Error("failed to close listener", "error", err)
		}
		listener = nil
	}
	if *llmShutdown {
		time.AfterFunc(3*time.Second, shutdown)
	}

	slog.Info("listening", "port", *port)

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigs
		shutdown()
	}()

	for {
		client, err := listener.Accept()
		if err != nil {
			if listener != nil {
				slog.Error("accept failed", "error", err)
			}
			return
		}

		target, err := scheduler.Connect(ctx)
		if err != nil {
			slog.Debug("failed to start service", "error", err)
			if err := client.Close(); err != nil {
				slog.Error("failed to close client", "error", err)
			}
			continue
		}

		go func(conn net.Conn) {
			proxyRequests(conn, target)
			scheduler.Disconnect(ctx)
		}(client)
	}
}

func proxyRequests(client net.Conn, target string) {
	defer func() {
		if err := client.Close(); err != nil {
			slog.Error("failed to close client", "error", err)
		}
	}()

	server, err := net.Dial("tcp", target)
	if err != nil {
		slog.Error("failed to connect", "target", target, "error", err)
		return
	}
	defer func() {
		if err := server.Close(); err != nil {
			slog.Error("failed to close server", "error", err)
		}
	}()

	slog.Debug("proxying", "client", client.RemoteAddr(), "server", server.RemoteAddr())

	ch := make(chan error, 2)
	go func() { _, e := io.Copy(server, client); ch <- e }()
	go func() { _, e := io.Copy(client, server); ch <- e }()

	err = <-ch
	if err != nil && err != io.EOF {
		slog.Debug("copy error", "error", err)
	}
}
