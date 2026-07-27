package service

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

type Scheduler struct {
	mutex     sync.Mutex
	timeout   time.Duration
	service   Service
	target    string
	stopTimer *time.Timer
	count     int
}

func NewScheduler(s Service, timeout time.Duration) *Scheduler {
	return &Scheduler{service: s, timeout: timeout}
}

func (s *Scheduler) Connect(ctx context.Context) (string, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.count++
	slog.Debug("connected", "connections", s.count)

	if s.stopTimer != nil {
		s.stopTimer.Stop()
		s.stopTimer = nil
	}

	if s.target != "" {
		return s.target, nil
	}
	var err error
	slog.Debug("starting")

	s.target, err = s.service.Start(ctx)
	if err != nil {
		return "", err
	}
	slog.Info("started", "target", s.target)
	return s.target, nil
}

func (s *Scheduler) Disconnect() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.count--
	slog.Debug("disconnected", "connections", s.count)

	if s.count == 0 {
		slog.Debug("idle")
		if s.stopTimer != nil {
			panic("another stopTimer was active")
		}
		s.stopTimer = time.AfterFunc(s.timeout, func() {
			s.mutex.Lock()
			defer s.mutex.Unlock()
			slog.Debug("stopping")

			_ = s.service.Stop(context.Background())
			s.target = ""
			slog.Info("stopped")
		})
	}
}
