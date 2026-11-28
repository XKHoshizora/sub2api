package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"time"
)

// Install before Serve. Preserve any context values supplied by the server.
func withRequestCancellation(server *http.Server) context.CancelFunc {
	base := server.BaseContext
	root, cancel := context.WithCancel(context.Background())
	server.BaseContext = func(listener net.Listener) context.Context {
		if base == nil {
			return root
		}
		ctx, stop := context.WithCancel(base(listener))
		context.AfterFunc(root, stop)
		return ctx
	}
	return cancel
}

func drainHTTP(server *http.Server, cancelRequests context.CancelFunc, grace, finish time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()
	if err := server.Shutdown(ctx); err == nil {
		return nil
	}

	// Stop upstream reads after the normal drain budget. Keep the connection
	// available briefly for the handler's error frame and usage finalization.
	log.Print("HTTP drain deadline reached; canceling remaining requests")
	cancelRequests()
	final, stop := context.WithTimeout(context.Background(), finish)
	defer stop()
	if err := server.Shutdown(final); err != nil {
		if closeErr := server.Close(); closeErr != nil {
			log.Printf("Closing remaining HTTP connections: %v", closeErr)
		}
		return err
	}
	return nil
}
