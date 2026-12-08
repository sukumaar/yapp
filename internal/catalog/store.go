package catalog

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/sukumaar/yapp/internal/fileutil"
)

const SourceURL = "https://raw.githubusercontent.com/sukumaar/yapp-catalog/main/catalog.yaml"
const maxCatalogSize = 4 << 20

// Default reads the last validated catalog saved by yapp update.
func Default() (Catalog, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Catalog{}, fmt.Errorf("find user home: %w", err)
	}
	directory := filepath.Join(home, ".yapp")
	if err := checkDirectory(directory); err != nil {
		return Catalog{}, err
	}
	path := filepath.Join(directory, "catalog.yaml")
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return Catalog{}, fmt.Errorf("catalog is missing; run 'yapp update' first")
	}
	if err != nil {
		return Catalog{}, fmt.Errorf("inspect catalog: %w", err)
	}
	if !info.Mode().IsRegular() {
		return Catalog{}, fmt.Errorf("catalog must be a regular file: %s", path)
	}
	file, err := os.Open(path)
	if err != nil {
		return Catalog{}, err
	}
	defer file.Close()
	data, err := readCatalog(file)
	if err != nil {
		return Catalog{}, err
	}
	return Parse(data)
}

// Update validates a remote catalog before atomically replacing the local copy.
func Update(ctx context.Context) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find user home: %w", err)
	}
	client := &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" {
			return fmt.Errorf("catalog redirect must use HTTPS")
		}
		if len(via) >= 10 {
			return fmt.Errorf("too many catalog redirects")
		}
		return nil
	}}
	return update(ctx, client, SourceURL, filepath.Join(home, ".yapp"))
}

func update(ctx context.Context, client *http.Client, source, directory string) error {
	if err := checkDirectory(directory); err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return err
	}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("download catalog: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download catalog: HTTP %d", response.StatusCode)
	}
	data, err := readCatalog(response.Body)
	if err != nil {
		return err
	}
	if _, err := Parse(data); err != nil {
		return fmt.Errorf("invalid downloaded catalog: %w", err)
	}
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return err
	}
	if err := checkDirectory(directory); err != nil {
		return err
	}
	if err := fileutil.AtomicWrite(filepath.Join(directory, "catalog.yaml"), data, 0o600); err != nil {
		return fmt.Errorf("save catalog: %w", err)
	}
	return nil
}

func checkDirectory(directory string) error {
	info, err := os.Lstat(directory)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("YAPP home must be a real directory: %s", directory)
	}
	return nil
}

func readCatalog(reader io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, maxCatalogSize+1))
	if err != nil {
		return nil, fmt.Errorf("read catalog: %w", err)
	}
	if len(data) > maxCatalogSize {
		return nil, fmt.Errorf("catalog exceeds %d bytes", maxCatalogSize)
	}
	return data, nil
}
