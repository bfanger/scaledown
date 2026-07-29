package service

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os/exec"
	"runtime"
	"time"
)

type StartStopService struct {
	Up     string
	Down   string
	Target string
}

func NewStartStopService(up, down, target string) (*StartStopService, error) {
	if up == "" {
		return nil, fmt.Errorf("start command must not be empty")
	}
	if down == "" {
		return nil, fmt.Errorf("stop command must not be empty")
	}
	if target == "" {
		return nil, fmt.Errorf("target address must not be empty")
	}
	return &StartStopService{
		Up:     up,
		Down:   down,
		Target: target,
	}, nil
}

func (s *StartStopService) Start(ctx context.Context) (string, error) {
	slog.Debug("starting service", "command", s.Up)
	cmd := shellCommand(ctx, s.Up)
	output, err := cmd.CombinedOutput()
	if err != nil {
		slog.Debug("command failed", "start", s.Up, "output", string(output), "error", err)
		return "", fmt.Errorf("command failed: %s: %w", string(output), err)
	}
	slog.Debug("command succeeded", "start", s.Up, "output", string(output))
	time.Sleep(time.Second)
	if err := s.waitFor(ctx, true); err != nil {
		return "", fmt.Errorf("service is not up: %w", err)
	}
	return s.Target, nil
}

func (s *StartStopService) Stop(ctx context.Context) error {
	slog.Debug("stopping service", "command", s.Down)

	cmd := shellCommand(ctx, s.Down)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("stop command failed: %s: %w", string(output), err)
	}
	slog.Debug("command succeeded", "stop", s.Down, "output", string(output))

	if err := s.waitFor(ctx, false); err != nil {
		slog.Debug("service did not go down", "target", s.Target, "error", err)
		return fmt.Errorf("service did not go down: %w", err)
	}
	return nil
}

func shellCommand(ctx context.Context, command string) *exec.Cmd {
	if runtime.GOOS == "windows" {
		return exec.CommandContext(ctx, "cmd", "/C", command)
	}
	return exec.CommandContext(ctx, "sh", "-c", command)
}

func (s *StartStopService) waitFor(ctx context.Context, up bool) error {
	for {
		conn, err := net.DialTimeout("tcp", s.Target, 2*time.Second)
		ready := err == nil
		if conn != nil {
			if err := conn.Close(); err != nil {
				slog.Error("failed to close probe-connection", "error", err)
			}
		}
		if up && ready == true {
			slog.Debug("target is up", "target", s.Target)
		} else if !up && ready == false {
			slog.Debug("target is down", "target", s.Target)
		} else {
			slog.Debug("still waiting", "wanted", up, "got", ready)
		}
		if ready == up {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("timed out waiting for service")
		case <-time.After(1 * time.Second):
		}
	}
}
