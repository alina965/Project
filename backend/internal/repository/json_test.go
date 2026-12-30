package repository

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"smartfridge/internal/model"
)

func TestFailedWritePreservesJSON(t *testing.T) {
	dir := t.TempDir()
	// Use a non-empty directory as the destination so rename fails reliably on all OSes.
	destination := filepath.Join(dir, "products.json")
	if err := os.Mkdir(destination, 0700); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(destination, "keep.txt")
	if err := os.WriteFile(sentinel, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	store := &JSONStore{dir: dir}
	if err := store.writeProducts([]model.Product{}); err == nil {
		t.Fatal("expected write failure")
	}
	if data, err := os.ReadFile(sentinel); err != nil || string(data) != "keep" {
		t.Fatal("destination changed", err)
	}
	matches, _ := filepath.Glob(filepath.Join(dir, "products-*.tmp"))
	if len(matches) != 0 {
		t.Fatal("temporary files leaked")
	}
}

func TestDeletingLastPackageWritesArray(t *testing.T) {
	store := &JSONStore{dir: t.TempDir()}
	if err := store.Add(model.Product{ID: "one", Name: "Молоко", ExpiresAt: "2099-01-01"}); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete("one"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(store.dir, "products.json"))
	if err != nil {
		t.Fatal(err)
	}
	var products []model.Product
	if err := json.Unmarshal(data, &products); err != nil || products == nil || len(products) != 0 {
		t.Fatal(string(data), err)
	}
	if err := store.Delete("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
}
