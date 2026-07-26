package service

import "context"

type Service interface {
	Start() (target string, err error)
	Stop(ctx context.Context) error
}
