package cli

import (
	"context"
	"fmt"
	"strings"
)

type Mux struct {
	handlers map[string]Handler
}

func NewMux() *Mux {
	return &Mux{
		handlers: make(map[string]Handler),
	}
}

func (m *Mux) match(args []string) (Handler, []string, bool) {
	n := 0
	for n < len(args) && !strings.HasPrefix(args[n], "--") {
		n++
	}

	for i := n; i > 0; i-- {
		if h, ok := m.handlers[strings.Join(args[:i], " ")]; ok {
			return h, args[i:], true
		}
	}
	return nil, nil, false
}

func (m *Mux) Run(ctx context.Context, io *IO, args []string) error {
	h, rest, ok := m.match(args)
	if !ok {
		return fmt.Errorf("no match for command: %s", strings.Join(args, " "))
	}

	return h.Run(ctx, io, rest)
}

func (m *Mux) Handle(cmd string, h Handler) {
	m.handlers[cmd] = h
}
