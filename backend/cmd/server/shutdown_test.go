package main

import (
	"bufio"
	"errors"
	"io"
	"net"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

type streamTestListener struct {
	conn   chan net.Conn
	closed chan struct{}
	once   sync.Once
}

func (l *streamTestListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.conn:
		return c, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}
func (l *streamTestListener) Close() error   { l.once.Do(func() { close(l.closed) }); return nil }
func (l *streamTestListener) Addr() net.Addr { return &net.TCPAddr{} }

func TestDrainInFlightSSE(t *testing.T) {
	for _, tc := range []struct {
		name  string
		grace time.Duration
		want  string
	}{{"finishes", 3 * time.Second, "message_stop"}, {"deadline", 50 * time.Millisecond, "error"}} {
		t.Run(tc.name, func(t *testing.T) {
			finish := make(chan struct{})
			srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = io.WriteString(w, "event: message_start\ndata: {}\n\n")
				if err := http.NewResponseController(w).Flush(); err != nil {
					t.Errorf("flush message_start: %v", err)
					return
				}
				select {
				case <-finish:
					_, _ = io.WriteString(w, "event: message_stop\ndata: {}\n\n")
				case <-r.Context().Done():
					_, _ = io.WriteString(w, "event: error\ndata: {}\n\n")
				}
			})}
			cancel := withRequestCancellation(srv)
			defer cancel()
			listener := &streamTestListener{conn: make(chan net.Conn), closed: make(chan struct{})}
			serveErr := make(chan error, 1)
			go func() { serveErr <- srv.Serve(listener) }()
			t.Cleanup(func() {
				if err := srv.Close(); err != nil {
					t.Error(err)
				}
				if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
					t.Errorf("Serve returned %v", err)
				}
			})
			client, server := net.Pipe()
			t.Cleanup(func() { _ = client.Close() })
			_ = client.SetDeadline(time.Now().Add(5 * time.Second))
			listener.conn <- server
			if _, err := io.WriteString(client, "GET / HTTP/1.1\r\nHost: test\r\n\r\n"); err != nil {
				t.Fatal(err)
			}
			response, err := http.ReadResponse(bufio.NewReader(client), nil)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = response.Body.Close() })
			end := make(chan error, 1)
			go func() { end <- drainHTTP(srv, cancel, tc.grace, 2*time.Second) }()
			select {
			case <-listener.closed:
			case <-time.After(time.Second):
				t.Fatal("listener still accepting requests")
			}
			if tc.want == "message_stop" {
				close(finish)
			}
			body, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			if err = <-end; err != nil {
				t.Fatal(err)
			}
			lines := []string{}
			for _, line := range strings.Split(string(body), "\n") {
				if s, ok := strings.CutPrefix(line, "event: "); ok {
					lines = append(lines, s)
				}
			}
			if !reflect.DeepEqual(lines, []string{"message_start", tc.want}) {
				t.Fatal(lines)
			}
		})
	}
}
