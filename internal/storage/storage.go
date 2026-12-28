package storage

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Store interface {
	Save(ctx context.Context, key string, r io.Reader) error
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}

type LocalStore struct {
	dir string
}

func NewLocal(dir string) *LocalStore {
	return &LocalStore{dir: dir}
}

func (s *LocalStore) filePath(key string) (string, error) {
	if key == "" || !filepath.IsLocal(key) || strings.ContainsAny(key, `/\`) {
		return "", os.ErrInvalid
	}

	root, err := filepath.Abs(s.dir)
	if err != nil {
		return "", err
	}

	path := filepath.Join(root, key)

	rel, err := filepath.Rel(root, path)
	if err != nil {
		return "", err
	}

	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", os.ErrInvalid
	}

	return path, nil
}

func (s *LocalStore) Save(ctx context.Context, key string, r io.Reader) error {
	_ = ctx

	path, err := s.filePath(key)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(s.dir, 0750); err != nil {
		return err
	}

	temp, err := os.CreateTemp(s.dir, ".upload-*")
	if err != nil {
		return err
	}

	tempName := temp.Name()
	defer os.Remove(tempName)

	if _, err := io.Copy(temp, r); err != nil {
		temp.Close()
		return err
	}

	if err := temp.Close(); err != nil {
		return err
	}

	return os.Rename(tempName, path)
}

func (s *LocalStore) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	_ = ctx

	path, err := s.filePath(key)
	if err != nil {
		return nil, err
	}

	return os.Open(path)
}

func (s *LocalStore) Delete(ctx context.Context, key string) error {
	_ = ctx

	path, err := s.filePath(key)
	if err != nil {
		return err
	}

	return os.Remove(path)
}
