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
		s.count++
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
	slog.Info("started", "target", s.target)
	s.count++
	if s.count < 1 {
		slog.Warn("Number of connections was negative, forcing back to 1", "connections", s.count)
		s.count = 1
	}
	return s.target, nil
}

func (s *Scheduler) Disconnect(ctx context.Context) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.count--

	slog.Debug("guest disconnected", "connections", s.count)

	if s.count == 0 {
		slog.Debug("idle")
		if s.idleTimer != nil {
			slog.Warn("another stopTimer was active")
		} else {
			s.idleTimer = time.AfterFunc(s.timeout, func() {
				if err := s.StopService(ctx); err != nil {
					slog.Error("failed to stop service", "error", err)
				}
			})
		}
	} else if s.count < 0 {
		slog.Error("more disconnects than connects")
	}
}

func (s *Scheduler) StopService(ctx context.Context) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	slog.Debug("stopping")

	if s.idleTimer != nil {
		s.idleTimer.Stop()
		s.idleTimer = nil
	}
	s.count = 0
	timeout, cancel := context.WithTimeout(ctx, 30*time.Second)
	err := s.service.Stop(timeout)
	cancel()
	if err != nil {
		return err
	}
	s.target = ""
	slog.Info("stopped")
	return nil
}
