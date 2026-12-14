package web

import (
	"fmt"
	"net/http"
	"strconv"
)

type parser[T any] func(string) (T, error)

type ParamSource struct {
	lookup func(string) (string, bool)
}

func PathParams(r *http.Request) *ParamSource {
	return &ParamSource{
		lookup: func(name string) (string, bool) {
			v := r.PathValue(name)
			return v, v != ""
		},
	}
}

func QueryParams(r *http.Request) *ParamSource {
	q := r.URL.Query()
	return &ParamSource{
		lookup: func(name string) (string, bool) {
			if !q.Has(name) {
				return "", false
			}
			return q.Get(name), true
		},
	}
}

func param[T any](p *ParamSource, name string, parse parser[T]) (T, error) {
	var zero T

	raw, ok := p.lookup(name)
	if !ok {
		return zero, fmt.Errorf("%s: %w", name, ErrValueMissing)
	}

	v, err := parse(raw)
	if err != nil {
		return zero, fmt.Errorf("%s: parse value: %w", name, err)
	}

	return v, nil
}

func (p *ParamSource) Int(name string) (int, error) {
	return param(p, name, strconv.Atoi)
}

func (p *ParamSource) String(name string) (string, error) {
	v, ok := p.lookup(name)
	if !ok {
		return "", fmt.Errorf("%s: %w", name, ErrValueMissing)
	}
	return v, nil
}
