package dashboard

import (
	"net"
	"net/http"
	"testing"
)

// freeAddr is a local address nothing listens on.
func freeAddr(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().String()
}

func TestServer_Listen(t *testing.T) {
	newServer := func(t *testing.T) *Server {
		t.Helper()
		store, err := newStore(t.TempDir(), newFakeClock(t0).Now)
		if err != nil {
			t.Fatal(err)
		}
		return NewServer(store)
	}
	unexpected := func(t *testing.T) func(error) {
		return func(err error) { t.Errorf("serving failed: %v", err) }
	}

	t.Run("serves the page until it is stopped, and frees the address", func(t *testing.T) {
		addr := freeAddr(t)

		stop, err := newServer(t).Listen(addr, unexpected(t))
		if err != nil {
			t.Fatalf("Listen() error = %v", err)
		}
		resp, err := http.Get("http://" + addr + "/")
		if err != nil {
			t.Fatalf("GET / error = %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("status = %d, want 200", resp.StatusCode)
		}

		stop()

		again, err := newServer(t).Listen(addr, unexpected(t))
		if err != nil {
			t.Fatalf("Listen() on the freed address error = %v", err)
		}
		again()
	})

	t.Run("an address that is taken", func(t *testing.T) {
		addr := freeAddr(t)
		stop, err := newServer(t).Listen(addr, unexpected(t))
		if err != nil {
			t.Fatalf("Listen() error = %v", err)
		}
		defer stop()

		second, err := newServer(t).Listen(addr, unexpected(t))

		if err == nil {
			second()
			t.Error("Listen() on a taken address error = nil, want an error")
		}
	})
}
