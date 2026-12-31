package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGreet(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(greet))
	defer s.Close()
	if err := health(s.URL + "/health"); err != nil {
		t.Fatal(err)
	}
	resp, err := http.Get(s.URL + "/Ada")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil || string(b) != "Hello, Ada! This is dev.\n" {
		t.Errorf("got %q, %v", b, err)
	}
}

func TestHealthSaysWhatIsWrong(t *testing.T) {
	s := httptest.NewServer(http.NotFoundHandler())
	if err := health(s.URL); err == nil {
		t.Error("404 counts as healthy")
	}
	s.Close()
	if err := health(s.URL); err == nil {
		t.Error("no server counts as healthy")
	}
}
