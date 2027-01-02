// Package server runs the HTTP server so that stopping it does not cut off the
// requests it is still answering.
package server

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// Run answers requests on listener until ctx is cancelled. It then takes no new
// ones and gives those in progress up to grace to finish. It returns nil after a
// clean stop, and an error if the server failed or the time ran out.
func Run(ctx context.Context, s *http.Server, listener net.Listener, grace time.Duration) error {
	failed := make(chan error, 1)
	go func() {
		failed <- s.Serve(listener)
	}()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	// A fresh context: ctx is already cancelled, so it would leave no time at all.
	stopCtx, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()

	if err := s.Shutdown(stopCtx); err != nil {
		return err
	}

	if err := <-failed; !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}
