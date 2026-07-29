package service

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/bfanger/scaledown/internal/dummy"
)

func dummyService() Service {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	_ = l.Close()
	port := l.Addr().String()
	return dummy.NewHelloWorld(port)
}

func TestSchedulerConnectDisconnect(t *testing.T) {
	scheduler := NewScheduler(dummyService(), 500*time.Millisecond)

	// First connect should start the service
	target1, err := scheduler.Connect(context.Background())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	if target1 == "" {
		t.Fatal("expected non-empty target")
	}

	// Second connect should reuse the same target
	target2, err := scheduler.Connect(context.Background())
	if err != nil {
		t.Fatalf("second Connect failed: %v", err)
	}
	if target1 != target2 {
		t.Fatalf("expected same target, got %q vs %q", target2, target1)
	}

	// Disconnect twice to balance the two Connects
	scheduler.Disconnect(context.Background())
	scheduler.Disconnect(context.Background())

	// Wait for the idle timer to fire and stop the service
	time.Sleep(700 * time.Millisecond)

	// After idle stop, target should be cleared
	scheduler.mutex.Lock()
	if scheduler.target != "" {
		t.Errorf("expected empty target after idle stop, got %q", scheduler.target)
	}
	scheduler.mutex.Unlock()
}

func TestSchedulerIdleTimerStopsOnReconnect(t *testing.T) {
	scheduler := NewScheduler(dummyService(), 500*time.Millisecond)

	_, err := scheduler.Connect(context.Background())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}

	// Disconnect to trigger idle timer
	scheduler.Disconnect(context.Background())

	// Wait a bit, then reconnect — this should cancel the idle timer
	time.Sleep(200 * time.Millisecond)
	_, err = scheduler.Connect(context.Background())
	if err != nil {
		t.Fatalf("reconnect failed: %v", err)
	}

	// Disconnect again to trigger a new idle timer
	scheduler.Disconnect(context.Background())
	time.Sleep(100 * time.Millisecond)

	scheduler.mutex.Lock()
	hasTimer := scheduler.idleTimer != nil
	scheduler.mutex.Unlock()
	if !hasTimer {
		t.Error("expected idle timer after second disconnect")
	}
}

func TestSchedulerDisconnectNoPanicOnDoubleDisconnect(t *testing.T) {
	scheduler := NewScheduler(dummyService(), 500*time.Millisecond)

	_, err := scheduler.Connect(context.Background())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}

	// Disconnect more times than Connect — should not panic
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("unexpected panic: %v", r)
		}
	}()
	scheduler.Disconnect(context.Background())
	scheduler.Disconnect(context.Background())
}

func TestSchedulerStopService(t *testing.T) {
	scheduler := NewScheduler(dummyService(), 500*time.Millisecond)

	_, err := scheduler.Connect(context.Background())
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}

	// Explicitly stop instead of waiting for idle timer
	err = scheduler.StopService(context.Background())
	if err != nil {
		t.Fatalf("StopService failed: %v", err)
	}

	// Service should be stopped
	scheduler.mutex.Lock()
	if scheduler.target != "" {
		t.Errorf("expected empty target after stop, got %q", scheduler.target)
	}
	scheduler.mutex.Unlock()
}
