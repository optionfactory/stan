package site

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/optionfactory/stan/config"
)

func TestPublishSendsTheSiteToWalt(t *testing.T) {
	var method, path, authorization string
	var body []byte
	walt := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path, authorization = r.Method, r.URL.Path, r.Header.Get("Authorization")
		body, _ = io.ReadAll(r.Body)
	}))
	defer walt.Close()
	files := []File{{Path: "2026-12-18/index.html", Content: []byte("report")}, {Path: "index.html", Content: []byte("elenco")}}

	if err := Publish(context.Background(), config.Publish{URL: walt.URL + "/", Token: "segreto"}, files); err != nil {
		t.Fatal(err)
	}

	if method != http.MethodPut || path != "/api/site" || authorization != "Bearer segreto" {
		t.Errorf("request %s %s with %q, want PUT /api/site with the bearer token", method, path, authorization)
	}
	compressed, err := gzip.NewReader(bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	archive := tar.NewReader(compressed)
	sent := map[string]string{}
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		content, _ := io.ReadAll(archive)
		sent[header.Name] = string(content)
	}
	if sent["index.html"] != "elenco" || sent["2026-12-18/index.html"] != "report" {
		t.Errorf("archive holds %q, want index.html at its root and the week below", sent)
	}
}

func TestPublishRefusedByWaltIsAnError(t *testing.T) {
	walt := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Invalid publish token", http.StatusUnauthorized)
	}))
	defer walt.Close()

	err := Publish(context.Background(), config.Publish{URL: walt.URL, Token: "sbagliato"}, []File{{Path: "index.html"}})

	if err == nil {
		t.Fatal("no error on a 401")
	}
}
