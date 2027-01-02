package server_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"

	serverUtil "sl-api/util/server"
	testUtil "sl-api/util/test"
)

func TestRun_FinishesRequestsInProgress(t *testing.T) {
	t.Parallel()

	srv := start(t, 5*time.Second)
	status := srv.request()
	<-srv.started

	srv.stop()
	waitUntilRefused(t, srv.address)
	close(srv.finish)

	testUtil.Equal(t, <-status, http.StatusOK)
	testUtil.NoError(t, <-srv.result)
}

func TestRun_GivesUpAfterTheGracePeriod(t *testing.T) {
	t.Parallel()

	srv := start(t, 20*time.Millisecond)
	defer close(srv.finish)
	srv.request()
	<-srv.started

	srv.stop()

	testUtil.Equal(t, errors.Is(<-srv.result, context.DeadlineExceeded), true)
}

func TestRun_ReportsAServerThatCannotRun(t *testing.T) {
	t.Parallel()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	testUtil.NoError(t, err)
	testUtil.NoError(t, listener.Close())

	err = serverUtil.Run(context.Background(), &http.Server{}, listener, time.Second)
	testUtil.Equal(t, errors.Is(err, net.ErrClosed), true)
}

// start runs a server whose only handler waits for finish to be closed.
func start(t *testing.T, grace time.Duration) *runningServer {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	testUtil.NoError(t, err)

	ctx, stop := context.WithCancel(context.Background())
	srv := &runningServer{
		address: listener.Addr().String(),
		started: make(chan struct{}),
		finish:  make(chan struct{}),
		result:  make(chan error, 1),
		stop:    stop,
	}

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(srv.started)
		<-srv.finish
		w.WriteHeader(http.StatusOK)
	})

	go func() {
		srv.result <- serverUtil.Run(ctx, &http.Server{Handler: handler}, listener, grace)
	}()

	return srv
}

// waitUntilRefused returns once the server takes no new connections, which shows
// that it has begun to stop.
func waitUntilRefused(t *testing.T, address string) {
	t.Helper()

	for range 200 {
		conn, err := net.Dial("tcp", address)
		if err != nil {
			return
		}
		conn.Close()
		time.Sleep(5 * time.Millisecond)
	}

	t.Fatal("the server still takes new connections")
}

type runningServer struct {
	address string
	started chan struct{}
	finish  chan struct{}
	result  chan error
	stop    context.CancelFunc
}

// request sends one request and delivers its status, or 0 if it was cut off.
func (s *runningServer) request() <-chan int {
	status := make(chan int, 1)
	go func() {
		resp, err := http.Get("http://" + s.address)
		if err != nil {
			status <- 0
			return
		}
		defer resp.Body.Close()
		status <- resp.StatusCode
	}()

	return status
}
