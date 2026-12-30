package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewsHealth(t *testing.T) {
	old := baseURL
	defer func() { baseURL = old }()
	for _, c := range []struct {
		code   int
		body   string
		failed bool
	}{{429, "{}", true}, {200, "{}", true}, {200, `{"items":[]}`, false}} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(c.code); fmt.Fprint(w, c.body) }))
		baseURL = srv.URL
		_, err := GetNewsList("test", "test", []string{"test"}, 24)
		srv.Close()
		if (err != nil) != c.failed {
			t.Fatal(c)
		}
	}
}
