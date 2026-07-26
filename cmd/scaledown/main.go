package main

import (
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"scaledown/internal/service"
	"syscall"
	"time"
)

var logger *slog.Logger

func main() {

	port := flag.Int("port", 8888, "port to listen on (default: 8888)")
	llmShutdown := flag.Bool("llm-shutdown", false, "Stop after 3s")
	verbose := flag.Bool("v", false, "enable verbose logging")
	timeout := flag.Int("timeout", 300, "idle timeout in seconds (default: 300)")
	flag.Parse()

	if *verbose {
		logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
		slog.SetDefault(logger)
	}
	scheduler := service.NewScheduler(
		service.NewDummyService(),
		time.Duration(*timeout)*time.Second,
	)

	l, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		slog.Error("failed to listen", "port", *port, "error", err)
		os.Exit(1)
	}
	defer l.Close()

	if *llmShutdown {
		time.AfterFunc(3*time.Second, func() {
			slog.Info("3 seconds elapsed, shutting down")
			l.Close()
		})
	}

	slog.Info("listening", "port", *port)

	// graceful shutdown on SIGINT/SIGTERM
	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		value := <-done
		slog.Info("received signal, shutting down", "signal", value)
		l.Close()
	}()

	for {
		client, err := l.Accept()
		if err != nil {
			return // listener closed
		}

		// Ensure the service is running before accepting
		t, err := scheduler.Connect()
		if err != nil {
			slog.Debug("failed to start service", "error", err)
			client.Close()
			continue
		}

		go func(conn net.Conn) {
			handleConnection(conn, t)
			scheduler.Disconnect()
		}(client)
	}
}

func handleConnection(client net.Conn, target string) {
	defer client.Close()

	server, err := net.Dial("tcp", target)
	if err != nil {
		slog.Error("failed to connect", "target", target, "error", err)
		return
	}
	defer server.Close()

	slog.Debug("proxying", "client", client.RemoteAddr(), "server", server.RemoteAddr())

	// bidirectional copy
	ch := make(chan error, 2)
	go func() { _, e := io.Copy(server, client); ch <- e }()
	go func() { _, e := io.Copy(client, server); ch <- e }()

	err = <-ch
	if err != nil && err != io.EOF {
		slog.Debug("copy error", "error", err)
	}
}
