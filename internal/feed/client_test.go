package feed

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetch(t *testing.T) {
	data, cat := fixture(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.UserAgent() == "" {
			t.Error("empty agent")
		}
		switch r.URL.Path {
		case "/wait":
			w.Header().Set("Retry-After", "180")
			w.WriteHeader(429)
		case "/date":
			w.Header().Set("Retry-After", time.Now().UTC().Add(180*time.Second).Format(http.TimeFormat))
			w.WriteHeader(503)
		case "/timeout":
			<-r.Context().Done()
		default:
			w.Header().Set("Cache-Control", "public, max-age=150")
			w.Header().Set("Age", "20")
			w.Write(data)
		}
	}))
	defer srv.Close()
	c := Client{srv.Client(), srv.URL, cat}
	s, d, err := c.Fetch(t.Context())
	if err != nil || len(s.Events) != 3 || d != 130*time.Second {
		t.Fatal(s, d, err)
	}
	for _, path := range []string{"/wait", "/date"} {
		c.URL = srv.URL + path
		if s, d, err = c.Fetch(t.Context()); err == nil || d < 178*time.Second || d > 180*time.Second || len(s.Events) != 0 {
			t.Fatal(d, err)
		}
	}
	c.URL = srv.URL + "/timeout"
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, _, err = c.Fetch(ctx); err == nil {
		t.Fatal("timeout ignored")
	}
}
