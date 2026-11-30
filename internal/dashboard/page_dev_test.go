package dashboard

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestServer_ServeWebFrom(t *testing.T) {
	t.Run("the page is put together from the files, and never cached", func(t *testing.T) {
		store, err := newStore(t.TempDir(), newFakeClock(t0).Now)
		if err != nil {
			t.Fatal(err)
		}
		files := fstest.MapFS{"web/page/index.html": {Data: []byte("<style>/*styles*/</style><script>/*scripts*/</script>")}}
		for _, name := range pageStyles {
			files["web/styles/"+name] = &fstest.MapFile{Data: []byte("a{}")}
		}
		for _, name := range pageScripts {
			files["web/scripts/"+name] = &fstest.MapFile{Data: []byte("x()")}
		}
		server := NewServer(store)
		server.ServeWebFrom(files)
		served := httptest.NewServer(server.Handler())
		defer served.Close()

		req, _ := http.NewRequest(http.MethodGet, served.URL+"/", nil)
		resp, body := send(t, req)

		if resp.StatusCode != http.StatusOK {
			t.Errorf("status = %d, want 200", resp.StatusCode)
		}
		if got, want := resp.Header.Get("Cache-Control"), "no-store"; got != want {
			t.Errorf("Cache-Control = %q, want %q", got, want)
		}
		want := "<style>" + lines("a{}", len(pageStyles)) + "</style><script>" + lines("x()", len(pageScripts)) + "</script>"
		if got := string(body); got != want {
			t.Errorf("body = %q, want %q", got, want)
		}
	})
}

// lines is text repeated n times, one per line.
func lines(text string, n int) string {
	out := ""
	for i := 0; i < n; i++ {
		if i > 0 {
			out += "\n"
		}
		out += text
	}
	return out
}
