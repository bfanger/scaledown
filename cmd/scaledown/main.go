package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"scaledown/internal/service"
	"syscall"
	"time"
)

func main() {
	listenPort := flag.Int("port", 8888, "port to listen on (default: 8888)")
	llmShutdown := flag.Bool("llm-shutdown", false, "shutdown after 3 seconds")
	flag.Parse()

	scheduler := NewScheduler(service.NewDummyService())

	l, err := net.Listen("tcp", fmt.Sprintf(":%d", *listenPort))
	if err != nil {
		log.Fatalf("failed to listen on port %d: %v", *listenPort, err)
	}
	defer l.Close()

	if *llmShutdown {
		log.Printf("llm-shutdown enabled, will shutdown after 3 seconds")
		time.AfterFunc(3*time.Second, func() {
			log.Printf("llm-shutdown: shutting down after 3 seconds")
			l.Close()
		})
	}

	log.Printf("tcp proxy listening on :%d", *listenPort)

	// graceful shutdown on SIGINT/SIGTERM
	sigch := make(chan os.Signal, 1)
	signal.Notify(sigch, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigch
		log.Printf("received %v, shutting down", sig)
		l.Close()
	}()

	for {
		client, err := l.Accept()
		if err != nil {
			return // listener closed
		}

		// Ensure the service is running before accepting
		t, err := scheduler.EnsureService()
		if err != nil {
			log.Printf("failed to start service: %v", err)
			client.Close()
			continue
		}

		scheduler.ConnConnected()
		go func(conn net.Conn) {
			handleConnection(conn, t)
			scheduler.ConnDisconnected()
		}(client)
	}
}

func handleConnection(client net.Conn, target string) {
	defer client.Close()

	server, err := net.Dial("tcp", target)
	if err != nil {
		log.Printf("failed to connect to %s: %v", target, err)
		return
	}
	defer server.Close()

	log.Printf("proxying %s <-> %s", client.RemoteAddr(), server.RemoteAddr())

	// bidirectional copy
	ch := make(chan error, 2)
	go func() { _, e := io.Copy(server, client); ch <- e }()
	go func() { _, e := io.Copy(client, server); ch <- e }()

	err = <-ch
	if err != nil && err != io.EOF {
		log.Printf("copy error: %v", err)
	}
}
