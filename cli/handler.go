package cli

import (
	"context"
	"io"
)

type IO struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

type Handler interface {
	Run(ctx context.Context, io *IO, args []string) error
}

type HandlerFunc func(ctx context.Context, io *IO, args []string) error

func (f HandlerFunc) Run(ctx context.Context, io *IO, args []string) error {
	return f(ctx, io, args)
}
