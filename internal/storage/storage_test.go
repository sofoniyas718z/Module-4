package storage

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalStoreSaveOpenDelete(t *testing.T) {
	store := NewLocal(filepath.Join(t.TempDir(), "uploads"))
	ctx := context.Background()

	content := []byte("test image content")

	if err := store.Save(ctx, "test.jpg", bytes.NewReader(content)); err != nil {
		t.Fatal(err)
	}

	file, err := store.Open(ctx, "test.jpg")
	if err != nil {
		t.Fatal(err)
	}

	got, err := io.ReadAll(file)
	if err != nil {
		file.Close()
		t.Fatal(err)
	}

	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(got, content) {
		t.Fatal("saved content does not match original content")
	}

	if err := store.Delete(ctx, "test.jpg"); err != nil {
		t.Fatal(err)
	}

	if _, err := store.Open(ctx, "test.jpg"); !os.IsNotExist(err) {
		t.Fatal("expected file to be deleted")
	}
}

func TestLocalStoreRejectsPathTraversal(t *testing.T) {
	store := NewLocal(t.TempDir())
	ctx := context.Background()

	keys := []string{
		"../outside.txt",
		"..\\outside.txt",
		"folder/file.jpg",
		"",
	}

	for _, key := range keys {
		err := store.Save(ctx, key, bytes.NewReader([]byte("malicious")))

		if err == nil {
			t.Errorf("expected key %q to be rejected", key)
		}
	}
}
