package site

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/optionfactory/stan/config"
)

// Publish replaces the site that walt serves at cfg.URL with files, sent as a gzipped tar in
// one request. walt keeps only the last site it received, so files must be the whole site.
func Publish(ctx context.Context, cfg config.Publish, files []File) error {
	var body bytes.Buffer
	compressed := gzip.NewWriter(&body)
	archive := tar.NewWriter(compressed)
	modified := time.Now()
	for _, f := range files {
		header := &tar.Header{Typeflag: tar.TypeReg, Name: f.Path, Mode: 0o644, Size: int64(len(f.Content)), ModTime: modified}
		if err := archive.WriteHeader(header); err != nil {
			return fmt.Errorf("archivio del sito non creato: %w", err)
		}
		if _, err := archive.Write(f.Content); err != nil {
			return fmt.Errorf("archivio del sito non creato: %w", err)
		}
	}
	if err := archive.Close(); err != nil {
		return fmt.Errorf("archivio del sito non creato: %w", err)
	}
	if err := compressed.Close(); err != nil {
		return fmt.Errorf("archivio del sito non creato: %w", err)
	}

	endpoint, err := url.JoinPath(cfg.URL, "api/site")
	if err != nil {
		return fmt.Errorf("indirizzo di walt %q non valido: %w", cfg.URL, err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPut, endpoint, &body)
	if err != nil {
		return fmt.Errorf("pubblicazione su %s: %w", endpoint, err)
	}
	request.Header.Set("Authorization", "Bearer "+cfg.Token)
	request.Header.Set("Content-Type", "application/gzip")
	// A redirect is reported, not followed: it points at a wrong url in [publish].
	client := &http.Client{
		Timeout:       60 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("walt non raggiungibile: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode > 299 {
		reason, _ := io.ReadAll(io.LimitReader(response.Body, 1024))
		return fmt.Errorf("walt ha rifiutato la pubblicazione su %s: %s %s", endpoint, response.Status, strings.TrimSpace(string(reason)))
	}
	return nil
}
