package catalog

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestUpdatePreservesCatalogOnFailure(t *testing.T) {
	data, err := os.ReadFile("testdata/catalog.yaml")
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	directory := filepath.Join(home, ".yapp")
	body, status := data, http.StatusOK
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}))
	defer server.Close()
	refresh := func() error { return update(context.Background(), server.Client(), server.URL, directory) }
	if err := refresh(); err != nil {
		t.Fatal(err)
	}
	if _, err := Default(); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name   string
		body   []byte
		status int
	}{
		{"invalid", []byte("apps: {}"), http.StatusOK},
		{"oversize", bytes.Repeat([]byte("x"), maxCatalogSize+1), http.StatusOK},
		{"http failure", nil, http.StatusNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			body, status = test.body, test.status
			if err := refresh(); err == nil {
				t.Fatal("accepted failed update")
			}
			saved, err := os.ReadFile(filepath.Join(directory, "catalog.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(saved, data) {
				t.Fatal("failed update changed previous catalog")
			}
		})
	}
}

func TestDefaultMissingAndSymlink(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if _, err := Default(); err == nil {
		t.Fatal("accepted missing catalog")
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(home, ".yapp")); err != nil {
		t.Fatal(err)
	}
	if _, err := Default(); err == nil {
		t.Fatal("accepted symlinked home")
	}
}
