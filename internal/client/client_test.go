package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSlotsDecode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/slots" {
			t.Fatalf("unexpected path %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"id":0,"n_ctx":4096,"is_processing":true,"id_task":7,
			"n_prompt_tokens":120,"n_prompt_tokens_processed":64,"n_prompt_tokens_cache":0,
			"next_token":[{"has_next_token":false,"has_new_line":false,"n_remain":-1,"n_decoded":12}]}]`))
	}))
	defer srv.Close()

	c, err := New(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	slots, err := c.Slots(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(slots) != 1 {
		t.Fatalf("slots=%d want 1", len(slots))
	}
	s := slots[0]
	if !s.IsProcessing || s.IDTask != 7 || s.Decoded() != 12 {
		t.Fatalf("bad slot decode: %+v", s)
	}
	if s.KVUsed() != 120 {
		t.Fatalf("kv=%d want 120", s.KVUsed())
	}
}

func TestBaseURLTrailingSlash(t *testing.T) {
	for _, base := range []string{"", "/", "/llama/"} {
		var got string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got = r.URL.Path
			_, _ = w.Write([]byte(`{"status":"ok"}`))
		}))
		c, err := New(srv.URL + base)
		if err != nil {
			srv.Close()
			t.Fatalf("base %q: %v", base, err)
		}
		_, err = c.Health(context.Background())
		srv.Close()
		if err != nil {
			t.Fatalf("base %q: %v", base, err)
		}
		want := base + "health"
		if want == "health" {
			want = "/health"
		}
		if got != want {
			t.Fatalf("base %q: path=%q want %q", base, got, want)
		}
	}
}

func TestNonOKStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusInternalServerError)
	}))
	defer srv.Close()
	c, _ := New(srv.URL)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := c.Props(ctx); err == nil {
		t.Fatal("expected error on 500")
	}
}

func TestInvalidURL(t *testing.T) {
	if _, err := New("not a url"); err == nil {
		t.Fatal("expected error")
	}
	if _, err := New("ftp://x"); err == nil {
		t.Fatal("expected scheme error")
	}
}

func TestHealthRequiresStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"error":{"message":"backend unavailable"}}`))
	}))
	defer srv.Close()
	c, _ := New(srv.URL)
	if _, err := c.Health(context.Background()); err == nil {
		t.Fatal("expected error when /health has no status field")
	}
}
