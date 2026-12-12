package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// STR v1.17.0 answers 415 to an enable-ssh POST that is not JSON, so the
// launcher must send application/json with a JSON body.
func TestEnableSSHSendsJSON(t *testing.T) {
	var gotMethod, gotPath, gotType, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath, gotType = r.Method, r.URL.Path, r.Header.Get("Content-Type")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		if gotType != "application/json" {
			http.Error(w, "unsupported media type", http.StatusUnsupportedMediaType)
			return
		}
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	if err := enableSSH(srv.URL); err != nil {
		t.Fatalf("enableSSH: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/agent/enable-ssh" {
		t.Errorf("got %s %s, want POST /api/agent/enable-ssh", gotMethod, gotPath)
	}
	if gotType != "application/json" || gotBody != "{}" {
		t.Errorf("got Content-Type %q body %q, want application/json {}", gotType, gotBody)
	}
}

func TestEnableSSHReportsRefusal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unsupported media type", http.StatusUnsupportedMediaType)
	}))
	defer srv.Close()
	if err := enableSSH(srv.URL); err == nil {
		t.Fatal("enableSSH returned nil for a 415 answer")
	}
}
