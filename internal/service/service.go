package service

import "context"

type Service interface {
	Start(ctx context.Context) (target string, err error)
	Stop(ctx context.Context) error
}
