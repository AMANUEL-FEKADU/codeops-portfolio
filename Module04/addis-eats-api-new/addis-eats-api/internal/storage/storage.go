package storage

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ErrUnsafePath is returned when a resolved path escapes the upload root directory.
var ErrUnsafePath = errors.New("unsafe storage path")

// Store abstracts object persistence so LocalStore can later be swapped for S3 (Day 64).
type Store interface {
	Save(ctx context.Context, key string, r io.Reader) error
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}

// LocalStore stores files on disk sharded by the first two characters of the key.
type LocalStore struct {
	dir string
}

// NewLocal ensures dir exists and returns a LocalStore rooted at its absolute path.
func NewLocal(dir string) (*LocalStore, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(absDir, 0o750); err != nil {
		return nil, err
	}
	return &LocalStore{dir: absDir}, nil
}

func (s *LocalStore) pathFor(key string) (string, error) {
	if len(key) < 3 || strings.Contains(key, "..") || strings.ContainsAny(key, `/\`) {
		return "", ErrUnsafePath
	}
	shard := key[:2]
	full := filepath.Join(s.dir, "dishes", shard, key)
	root := s.dir + string(os.PathSeparator)
	if !strings.HasPrefix(full, root) {
		return "", ErrUnsafePath
	}
	return full, nil
}

// Save writes to a temporary file in the target directory and atomically renames it (Day 64).
func (s *LocalStore) Save(_ context.Context, key string, r io.Reader) error {
	full, err := s.pathFor(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(filepath.Dir(full), ".upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	if _, err := io.Copy(tmp, r); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), full)
}

// Open returns a reader for the stored object identified by key.
func (s *LocalStore) Open(_ context.Context, key string) (io.ReadCloser, error) {
	full, err := s.pathFor(key)
	if err != nil {
		return nil, err
	}
	return os.Open(full)
}

// Delete removes the stored object for key (ignoring already-missing files).
func (s *LocalStore) Delete(_ context.Context, key string) error {
	full, err := s.pathFor(key)
	if err != nil {
		return err
	}
	if err := os.Remove(full); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
