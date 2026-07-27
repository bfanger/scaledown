package service

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

type Scheduler struct {
	mutex sync.Mutex
	// Time to wait stopping the service after nobody is using it
	timeout time.Duration
	service Service
	// Port and optional hostname
	target    string
	idleTimer *time.Timer
	// Number of active connections
	count int
}

func NewScheduler(s Service, timeout time.Duration) *Scheduler {
	return &Scheduler{service: s, timeout: timeout}
}

func (s *Scheduler) Connect(ctx context.Context) (string, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	slog.Debug("guest connected", "connections", s.count)

	if s.idleTimer != nil {
		s.idleTimer.Stop()
		s.idleTimer = nil
	}

	if s.target != "" {
		return s.target, nil
	}
	var err error
	slog.Debug("starting")

	timeout, cancel := context.WithTimeout(ctx, 30*time.Second)
	s.target, err = s.service.Start(timeout)
	cancel()
	if err != nil {
		return "", err
	}
	s.count++
	slog.Info("started", "target", s.target)
	return s.target, nil
}

func (s *Scheduler) Disconnect(ctx context.Context) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.count--
	if s.count < 0 {
		s.count = 0
	}
	slog.Debug("guest disconnected", "connections", s.count)

	if s.count == 0 {
		slog.Debug("idle")
		if s.idleTimer != nil {
			panic("another stopTimer was active")
		}
		s.idleTimer = time.AfterFunc(s.timeout, func() {
			s.mutex.Lock()
			defer s.mutex.Unlock()
			slog.Debug("stopping")

			timeout, cancel := context.WithTimeout(ctx, 30*time.Second)
			if err := s.service.Stop(timeout); err != nil {
				slog.Error("failed to stop service", "error", err)
			}
			cancel()
			s.target = ""
			slog.Info("stopped")
		})
	}
}
