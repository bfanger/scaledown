package service

import (
	"context"
	"log/slog"
	"net"
	"os/exec"
	"runtime"
	"time"

	"github.com/pkg/errors"
)

type StartStopService struct {
	Up     string
	Down   string
	Target string
}

func NewStartStopService(up, down, target string) *StartStopService {
	if up == "" || down == "" || target == "" {
		panic("start, stop and target must not be empty")
	}
	return &StartStopService{
		Up:     up,
		Down:   down,
		Target: target,
	}
}

func (s *StartStopService) Start(ctx context.Context) (string, error) {
	slog.Debug("starting service", "up", s.Up, "target", s.Target)
	cmd := shellCommand(ctx, s.Up)
	output, err := cmd.CombinedOutput()
	if err != nil {
		slog.Debug("start command failed", "up", s.Up, "output", string(output), "error", err)
		return "", errors.Wrap(err, "start command failed: "+string(output))
	}
	slog.Debug("start command succeeded", "up", s.Up, "output", string(output))

	if err := s.waitFor(ctx, true); err != nil {
		slog.Debug("service did not become ready", "target", s.Target, "error", err)
		return "", errors.Wrap(err, "service did not become ready")
	}
	slog.Debug("service is ready", "target", s.Target)

	return s.Target, nil
}

func (s *StartStopService) Stop(ctx context.Context) error {
	cmd := shellCommand(ctx, s.Down)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return errors.Wrap(err, "stop command failed: "+string(output))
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
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.Debug("waitFor timed out", "target", s.Target, "waiting_for_up", up)
			return errors.New("timed out waiting for service")
		case <-ticker.C:
			slog.Debug("waitFor tick", "target", s.Target, "waiting_for_up", up)
			conn, err := net.DialTimeout("tcp", s.Target, 2*time.Second)
			ready := err == nil
			if conn != nil {
				conn.Close()
			}
			if ready == up {
			slog.Debug("waitFor ready", "target", s.Target, "waiting_for_up", up)
				return nil
			}
			slog.Debug("waitFor not ready yet", "target", s.Target, "waiting_for_up", up, "ready", ready)
		}
	}
}
