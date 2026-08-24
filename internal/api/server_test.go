package api

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestHealthAndOperationalAPIs(t *testing.T) {
	root := t.TempDir()
	web := filepath.Join(root, "web")
	if err := os.MkdirAll(web, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"berth.html", "transfer.html", "tanks.html", "safety.html"} {
		if err := os.WriteFile(filepath.Join(web, name), []byte("<html>ok</html>"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	app, err := NewApplication(filepath.Join(root, "data"), web)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(app.Server.Handler())
	defer server.Close()
	for _, path := range []string{"/healthz", "/api/transfers", "/api/tanks", "/api/esd", "/berth", "/transfer", "/tanks", "/safety"} {
		response, err := http.Get(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Fatalf("%s returned %d", path, response.StatusCode)
		}
	}
}
