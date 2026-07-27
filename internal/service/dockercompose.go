package service

import (
	"context"
	"net"
	"os/exec"
	"strings"
	"time"

	"github.com/pkg/errors"
)

type DockerComposeService struct {
	ComposeFile string
	ServiceName string
	Target      string
}

func NewDockerComposeService(composeFile,
	serviceName,
	target string) *DockerComposeService {
	return &DockerComposeService{
		ComposeFile: composeFile,
		ServiceName: serviceName,
		Target:      target,
	}
}

func (d *DockerComposeService) Start(ctx context.Context) (string, error) {

	cmd := exec.CommandContext(ctx, "docker", "compose", "-f", d.ComposeFile, "up", d.ServiceName, "-d")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", errors.Wrap(err, "docker compose up failed: "+string(output))
	}

	if err := d.waitForReady(ctx); err != nil {
		return "", errors.Wrap(err, "service did not become ready")
	}

	return d.Target, nil
}

func (d *DockerComposeService) Stop(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "docker", "compose", "-f", d.ComposeFile, "stop", d.ServiceName, "-d")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return errors.Wrap(err, "docker compose stop failed: "+string(output))
	}
	return nil
}

func (d *DockerComposeService) waitForReady(ctx context.Context) error {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return errors.New("timed out waiting for service to become ready")
		case <-ticker.C:
			conn, err := net.DialTimeout("tcp", d.Target, 2*time.Second)
			if err == nil {
				conn.Close()
				return nil
			}
			// If the error contains "connection refused" or "no route to host", keep waiting
			if strings.Contains(err.Error(), "connection refused") ||
				strings.Contains(err.Error(), "no route to host") {
				continue
			}
			return errors.Wrap(err, "dial check failed")
		}
	}
}
