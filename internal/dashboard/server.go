package dashboard

import (
	"errors"
	"net"
	"net/http"
	"time"
)

// Server serves the dashboard UI and its JSON API.
type Server struct {
	store *Store
}

func NewServer(store *Store) *Server {
	return &Server{store: store}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("GET /api/streamers", s.handleStreamers)
	mux.HandleFunc("GET /api/streamer/{name}", s.handleStreamer)
	mux.HandleFunc("GET /api/bets", s.handleBets)
	return mux
}

// Listen serves the dashboard on addr in the background. It fails when the
// address cannot be listened on. stop closes the listener and every open
// connection, after which the address is free again. failed is called if
// serving ends for any other reason.
func (s *Server) Listen(addr string, failed func(error)) (stop func(), err error) {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	srv := &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	go func() {
		if err := srv.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			failed(err)
		}
	}()
	return func() { _ = srv.Close() }, nil
}
