package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGetBytes_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("hello"))
	}))
	defer ts.Close()

	c := NewClient(1*time.Second, 10*time.Second)
	b, err := c.getBytes(ts.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(b) != "hello" {
		t.Fatalf("got %q want %q", string(b), "hello")
	}
}

func TestGetBytes_BadStatus(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("boom"))
	}))
	defer ts.Close()

	c := NewClient(1*time.Second, 10*time.Second)
	_, err := c.getBytes(ts.URL)
	if err == nil {
		t.Fatalf("expected error for non-200 status")
	}
	if !strings.Contains(err.Error(), "bad status") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestFetchLocationAreaPage_Success(t *testing.T) {
	jsonStr := `{
		"count": 1,
		"next": "http://example.test/next",
		"previous": null,
		"results": [{"name":"pika","url":"/pika"}]
	}`
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(jsonStr))
	}))
	defer ts.Close()

	c := NewClient(1*time.Second, 10*time.Second)
	page, err := FetchLocationAreaPage(c, ts.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if page == nil {
		t.Fatalf("expected non-nil page")
	}
	if page.Count != 1 {
		t.Fatalf("count = %v; want 1", page.Count)
	}
	if len(page.Results) != 1 || page.Results[0].Name != "pika" {
		t.Fatalf("unexpected results: %+v", page.Results)
	}
	if page.Next == nil || *page.Next != "http://example.test/next" {
		t.Fatalf("next = %v; want http://example.test/next", page.Next)
	}
	if page.Previous != nil {
		t.Fatalf("previous = %v; want nil", page.Previous)
	}
}

func TestFetchLocationAreaPage_InvalidJSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("notjson"))
	}))
	defer ts.Close()

	c := NewClient(1*time.Second, 10*time.Second)
	_, err := FetchLocationAreaPage(c, ts.URL)
	if err == nil {
		t.Fatalf("expected error for invalid json")
	}
}

func TestFetchLocationAreaPage_EmptyURL(t *testing.T) {
	c := NewClient(1*time.Second, 10*time.Second)
	_, err := FetchLocationAreaPage(c, "")
	if err == nil {
		t.Fatalf("expected error for empty url")
	}
}
