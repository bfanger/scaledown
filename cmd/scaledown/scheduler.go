package main

import (
	"context"
	"log"
	"sync"
	"time"

	"scaledown/internal/service"
)

type Scheduler struct {
	mu        sync.Mutex
	service   service.Service
	target    string
	stopTimer *time.Timer
	active    int
}

func NewScheduler(s service.Service) *Scheduler {
	return &Scheduler{service: s}
}

func (s *Scheduler) EnsureService() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.stopTimer != nil {
		s.stopTimer.Stop()
		s.stopTimer = nil
	}

	if s.target != "" {
		return s.target, nil
	}
	var err error
	log.Printf("starting")

	s.target, err = s.service.Start()
	if err != nil {
		return "", err
	}
	log.Printf("started on %s", s.target)
	return s.target, nil
}

func (s *Scheduler) ConnConnected() {
	s.mu.Lock()
	s.active++
	s.mu.Unlock()
}

func (s *Scheduler) ConnDisconnected() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.active--
	count := s.active
	if count == 0 && s.stopTimer == nil {
		log.Printf("idle")

		s.stopTimer = time.AfterFunc(1*time.Second, func() {
			s.stopService()
		})
	}
}

func (s *Scheduler) stopService() {
	s.mu.Lock()
	defer s.mu.Unlock()
	log.Printf("stopping")

	_ = s.service.Stop(context.Background())
	s.target = ""
	log.Printf("stopped")
}
