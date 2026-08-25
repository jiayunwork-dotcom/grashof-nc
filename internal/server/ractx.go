package server

import (
	"context"
	"net/http"

	"grashof-nc/internal/nc"
)

func abortIfCancelled(r *http.Request) error {
	ctx, cancel := context.WithCancel(r.Context())
	cancel()
	return ctx.Err()
}

func evalRaWithCancel(r *http.Request, in nc.Input) (nc.RaResult, error) {
	if err := abortIfCancelled(r); err != nil {
		return nc.RaResult{}, err
	}
	return nc.EvaluateRa(in)
}
